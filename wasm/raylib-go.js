// runRaylibGo starts a Go program built for GOOS=js that calls C libraries, each
// of them an Emscripten module of its own: raylib, and what else the program
// imports. A module NAME is loaded from NAME.js, which defines create_NAME. The
// page has to load wasm_exec.js first.
async function runRaylibGo(url, { canvas, args = [], env = {} }) {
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
	await go.run(await WebAssembly.instantiate(program, go.importObject));
}
