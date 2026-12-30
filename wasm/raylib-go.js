// runRaylibGo starts a Go program built for GOOS=js that calls C libraries, each
// of them an Emscripten module of its own: raylib, and what else the program
// imports. A module NAME is loaded from NAME.js, which defines create_NAME. The
// page has to load wasm_exec.js first. The files, URLs relative to the page, are
// loaded before the start: raylib and Go open them by the same names. A name that
// ends with .files is a list of such files, one a line.
async function runRaylibGo(url, { canvas, args = [], env = {}, files = [] }) {
	const program = await WebAssembly.compileStreaming(fetch(url));
	const go = new Go();
	go.argv = [url, ...args];
	Object.assign(go.env, env);

	// Go calls the functions of a module directly. The modules have memories of
	// their own; package cmem copies between them and Go by NAME.mem. A memory
	// is a new ArrayBuffer after it has grown, so no view is kept.
	const memory = (p, n) => new Uint8Array(go._inst.exports.mem.buffer, p >>> 0, n >>> 0);
	const names = new Set(WebAssembly.Module.imports(program).map(i => i.module.replace(/\.mem$/, "")));
	await Promise.all([...names].filter(name => !(name in go.importObject)).map(async name => {
		await new Promise((resolve, reject) => {
			const script = Object.assign(document.createElement("script"), { src: name + ".js", onload: resolve });
			script.onerror = () => reject(new Error("cannot load " + script.src));
			document.head.append(script);
		});
		const module = globalThis[name] = await globalThis["create_" + name]({ canvas });
		go.importObject[name] = module.wasmExports;
		go.importObject[name + ".mem"] = {
			in: (dst, src, n) => module.HEAPU8.set(memory(src, n), dst >>> 0),
			out: (dst, src, n) => memory(dst, n).set(module.HEAPU8.subarray(src >>> 0, (src >>> 0) + (n >>> 0))),
		};
	}));
	if (globalThis.raylib) {
		const load = async name => {
			const response = await fetch(name.split("/").map(encodeURIComponent).join("/"));
			if (!response.ok) throw new Error(`cannot load ${name}: ${response.status}`);
			if (name.endsWith(".files")) {
				const list = await response.text();
				return Promise.all(list.split(/\r?\n/).filter(line => line).map(load));
			}
			const data = new Uint8Array(await response.arrayBuffer());
			raylib.FS.mkdirTree("/" + name.split("/").slice(0, -1).join("/"));
			raylib.FS.writeFile("/" + name, data);
		};
		await Promise.all(files.map(load));
		shareFiles(raylib.FS);
	}
	await go.run(await WebAssembly.instantiate(program, go.importObject));
}

// shareFiles gives Go the file system of raylib, FS of Emscripten: the files are
// in memory, and are gone when the page is closed. Go calls the functions of
// Node.js, those of wasm_exec.js have no files. 1 and 2 stay the console.
function shareFiles(FS) {
	const codes = { 2: "EACCES", 8: "EBADF", 10: "EBUSY", 20: "EEXIST", 28: "EINVAL", 31: "EISDIR", 32: "ELOOP",
		44: "ENOENT", 54: "ENOTDIR", 55: "ENOTEMPTY", 63: "EPERM", 69: "EROFS", 75: "EXDEV" };
	const call = f => function (...args) {
		const callback = args.pop();
		let result;
		try {
			result = f.apply(this, args);
		} catch (err) {
			if (!(err instanceof FS.ErrnoError)) throw err;
			callback(Object.assign(new Error("file error " + err.errno), { code: codes[err.errno] ?? "EIO" }));
			return;
		}
		callback(null, result);
	};
	const stat = s => ({
		...s, atimeMs: Number(s.atime), mtimeMs: Number(s.mtime), ctimeMs: Number(s.ctime),
		isDirectory: () => FS.isDir(s.mode),
	});
	const stream = fd => FS.getStreamChecked(fd);
	const { write } = fs;
	const functions = {
		chmod: (path, mode) => FS.chmod(path, mode),
		close: fd => FS.close(stream(fd)),
		fchmod: (fd, mode) => FS.fchmod(fd, mode),
		fstat: fd => stat(FS.fstat(fd)),
		ftruncate: (fd, length) => FS.ftruncate(fd, length),
		lstat: path => stat(FS.lstat(path)),
		mkdir: (path, mode) => { FS.mkdir(path, mode); },
		open: (path, flags, mode) => FS.open(path, flags, mode).fd,
		read: (fd, buffer, offset, length, position) => FS.read(stream(fd), buffer, offset, length, position ?? undefined),
		readdir: path => FS.readdir(path).filter(name => name !== "." && name !== ".."),
		rename: (from, to) => FS.rename(from, to),
		rmdir: path => FS.rmdir(path),
		stat: path => stat(FS.stat(path)),
		truncate: (path, length) => FS.truncate(path, length),
		unlink: path => FS.unlink(path),
		utimes: (path, atime, mtime) => FS.utime(path, atime * 1000, mtime * 1000),
	};
	for (const name in functions) fs[name] = call(functions[name]);
	const writeFile = call((fd, buffer, offset, length, position) =>
		FS.write(stream(fd), buffer, offset, length, position ?? undefined));
	fs.write = function (fd, ...args) {
		return (fd <= 2 ? write : writeFile).call(this, fd, ...args);
	};
	fs.constants = { O_WRONLY: 1, O_RDWR: 2, O_CREAT: 64, O_EXCL: 128, O_TRUNC: 512, O_APPEND: 1024, O_DIRECTORY: 65536 };
	process.cwd = () => FS.cwd();
	process.chdir = path => {
		try {
			FS.chdir(path);
		} catch (err) {
			throw Object.assign(new Error("cannot open " + path), { code: codes[err.errno] ?? "EIO" });
		}
	};
	globalThis.path = { resolve: path => path.startsWith("/") ? path : FS.cwd().replace(/\/$/, "") + "/" + path };
}
