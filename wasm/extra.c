// What the Go binding calls besides the generated functions.

#include <emscripten.h>
#include <stdlib.h>
#include <string.h>
#include "raylib.h"
#include "external/stb_rect_pack.h"

#define RAYGUI_IMPLEMENTATION
#include "raygui.h"

EMSCRIPTEN_KEEPALIVE void w_TraceLog(int level, const char *text) { TraceLog(level, "%s", text); }

EMSCRIPTEN_KEEPALIVE int w_packRects(int width, int height, int count, stbrp_rect *rects)
{
    stbrp_context context;
    stbrp_node *nodes = malloc(width*sizeof(stbrp_node));
    stbrp_init_target(&context, width, height, nodes, width);
    int res = stbrp_pack_rects(&context, rects, count);
    free(nodes);
    return res;
}

// The file loaders are Go functions, see utils_wasm.go.
EM_JS(unsigned char *, goLoadFile, (const char *loader, const char *name, int *size), {
    const r = Module[UTF8ToString(loader)](UTF8ToString(name));
    HEAP32[size >> 2] = r ? r[1] : 0;
    return r ? r[0] : 0;
})

static unsigned char *loadFileData(const char *name, int *size) { return goLoadFile("goLoadFileData", name, size); }
static char *loadFileText(const char *name) { int size; return (char *)goLoadFile("goLoadFileText", name, &size); }

EMSCRIPTEN_KEEPALIVE void w_SetLoadFileDataCallback(void) { SetLoadFileDataCallback(loadFileData); }
EMSCRIPTEN_KEEPALIVE void w_SetLoadFileTextCallback(void) { SetLoadFileTextCallback(loadFileText); }
