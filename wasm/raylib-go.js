// runRaylibGo starts a Go program built for GOOS=js that uses raylib-go: it
// loads raylib.wasm and gives its functions to the program. The page has to load
// raylib.js and wasm_exec.js first.
async function runRaylibGo(url, { canvas, args = [], env = {} }) {
	const program = fetch(url);
	const raylib = globalThis.raylib = await createRaylib({ canvas });
	const go = new Go();
	go.argv = [url, ...args];
	Object.assign(go.env, env);

	// Go calls the functions of raylib.wasm directly. The two modules have
	// memories of their own; package cmem copies between them. Either memory is
	// a new ArrayBuffer after it has grown, so no view is kept.
	go.importObject.raylib = raylib.wasmExports;
	go.importObject.cmem = {
		in: (dst, src, n) => raylib.HEAPU8.set(new Uint8Array(go._inst.exports.mem.buffer, src >>> 0, n >>> 0), dst >>> 0),
		out: (dst, src, n) => new Uint8Array(go._inst.exports.mem.buffer, dst >>> 0, n >>> 0).set(raylib.HEAPU8.subarray(src >>> 0, (src >>> 0) + (n >>> 0))),
	};
	const { instance } = await WebAssembly.instantiateStreaming(program, go.importObject);
	await go.run(instance);
}
