# raylib and raygui as one Emscripten module, raylib.js + raylib.wasm, for the
# GOOS=js build of raylib-go: Go has no cgo there and calls the functions of the
# module by go:wasmimport.
#
#   all       the module, and what a page needs to run a Go program with it
#   bindings  the Go files zz_*_wasm.go and the C files zz_*.c that they call,
#             made by raylib/internal/cgowasm from the cgo files and the headers
#   smoke     a Go program that tests the bindings: play.html?smoke.wasm
#   clean     remove what all and smoke have built; the bindings are kept
#
# raylib is built by its own Makefile, this one adds raygui and links. raygui is
# in the same module because it draws through the same raylib instance.

SHELL := /bin/sh

RAYLIB := ../external/raylib/src
RAYGUI := ../external/raygui/src
OUT ?= build
GO ?= go
EMCC ?= emcc
EMAR ?= emar
OPT ?= -O2

OBJ := $(OUT)/obj
LIB := $(OBJ)/libraylib.web.a

# The cgo files of the two packages.
RL := cgo rcore rgestures rlgl_cgo rmodels rshapes rtext rtextures raudio platform_desktop
GUI := cgo raygui

OBJS := $(addprefix $(OBJ)/,extra.o zz_raylib.o zz_raygui.o)
HEADERS := $(RAYLIB)/raylib.h $(RAYLIB)/rlgl.h $(RAYGUI)/raygui.h
GENERATOR := $(wildcard ../raylib/internal/cgowasm/*.go)
hand = $(filter-out ../$(1)/zz_%,$(wildcard ../$(1)/*_wasm.go))

# The functions that Go calls are exported by EMSCRIPTEN_KEEPALIVE, the linker
# drops what they do not use. Structs are passed as words, so the code must not
# rely on strict aliasing.
CFLAGS := $(OPT) -std=gnu99 -fno-strict-aliasing -I$(RAYLIB) -I$(RAYGUI)
LDFLAGS := $(OPT) \
	-sUSE_GLFW=3 -sMIN_WEBGL_VERSION=2 -sMAX_WEBGL_VERSION=2 \
	-sALLOW_MEMORY_GROWTH=1 -sMODULARIZE=1 -sEXPORT_NAME=create_raylib \
	-sEXPORTED_FUNCTIONS=_malloc,_free,_strlen \
	-sEXPORTED_RUNTIME_METHODS=wasmExports,HEAPU8,FS,UTF8ToString

PAGE := play.html raylib-go.js wasm_exec.js

.PHONY: all bindings smoke clean FORCE
.DELETE_ON_ERROR:

all: $(OUT)/raylib.js $(addprefix $(OUT)/,$(PAGE))

bindings: zz_raylib.c zz_raygui.c

zz_raylib.c: $(HEADERS) $(GENERATOR) $(patsubst %,../raylib/%.go,$(RL)) $(call hand,raylib)
	"$(GO)" run -C ../raylib ./internal/cgowasm -c ../wasm/$@ \
		-h $(RAYLIB)/raylib.h,$(RAYLIB)/rlgl.h $(addsuffix .go,$(RL))

zz_raygui.c: $(HEADERS) $(GENERATOR) $(patsubst %,../raygui/%.go,$(GUI)) $(call hand,raygui)
	"$(GO)" run -C ../raylib ./internal/cgowasm -dir ../raygui -prefix g_ -c ../wasm/$@ \
		-h $(RAYLIB)/raylib.h,$(RAYGUI)/raygui.h $(addsuffix .go,$(GUI))

$(OUT)/raylib.js: $(LIB) $(OBJS) Makefile
	"$(EMCC)" -o $@ $(OBJS) $(LIB) $(LDFLAGS)

# raylib's Makefile archives on every run; the copy is replaced only when the
# archive differs, so an unchanged library does not cause a link.
$(LIB): FORCE | $(OBJ)
	@$(MAKE) --no-print-directory -C $(RAYLIB) raylib \
		PLATFORM=PLATFORM_WEB GRAPHICS=GRAPHICS_API_OPENGL_ES3 \
		CC="$(EMCC)" AR="$(EMAR)" CUSTOM_CFLAGS="$(OPT)"
	@cmp -s $(RAYLIB)/libraylib.web.a $@ || cp $(RAYLIB)/libraylib.web.a $@

$(OBJ)/%.o: %.c $(HEADERS) | $(OBJ)
	"$(EMCC)" $(CFLAGS) -c $< -o $@

$(OUT)/play.html $(OUT)/raylib-go.js: $(OUT)/%: % | $(OBJ)
	cp $< $@

# The file belongs to the version of Go that builds the program.
$(OUT)/wasm_exec.js: FORCE | $(OBJ)
	@f="$$("$(GO)" env GOROOT)/lib/wasm/wasm_exec.js"; cmp -s "$$f" $@ || cp "$$f" $@

smoke: all
	GOOS=js GOARCH=wasm CGO_ENABLED=0 "$(GO)" build -C ../raygui -o "$(abspath $(OUT))/smoke.wasm" ./internal/wasmsmoke

$(OBJ):
	mkdir -p $@

FORCE:

clean:
	rm -rf $(OBJ) $(OUT)/raylib.js $(OUT)/raylib.wasm $(OUT)/smoke.wasm $(addprefix $(OUT)/,$(PAGE))
	rm -f $(RAYLIB)/libraylib.web.a $(addprefix $(RAYLIB)/,rcore.o rshapes.o rtextures.o rtext.o rmodels.o raudio.o)
