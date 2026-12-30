package main

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

// cType is a C type as far as the raylib headers use them.
type cType struct {
	name  string // "int", "Vector2", "void"; aliases are resolved
	stars int
	konst bool
}

func (t cType) isString() bool { return t.name == "char" && t.stars == 1 }

type cParam struct {
	name string
	typ  cType
}

type cFunc struct {
	name   string
	ret    cType
	params []cParam
	bad    string // why it cannot be called from wasm
}

type cField struct {
	name string
	typ  cType
	n    int // array length, 0 for a plain field, -1 if it is not known
}

type cStruct struct {
	name   string
	fields []cField
}

type header struct {
	funcs   map[string]*cFunc
	structs map[string]*cStruct
	alias   map[string]string
}

// scalars are the sizes of the 32-bit C ABI of Emscripten.
var scalars = map[string]int{
	"int": 4, "unsigned int": 4, "float": 4, "double": 8,
	"char": 1, "unsigned char": 1, "unsigned short": 2, "bool": 1,
	"int8_t": 1, "uint8_t": 1, "int16_t": 2, "uint16_t": 2,
	"int32_t": 4, "uint32_t": 4, "int64_t": 8, "uint64_t": 8,
}

var goScalar = map[string]string{
	"int": "int32", "unsigned int": "uint32", "float": "float32", "double": "float64",
	"char": "int8", "unsigned char": "uint8", "unsigned short": "uint16", "bool": "bool",
	"int8_t": "int8", "uint8_t": "uint8", "int16_t": "int16", "uint16_t": "uint16",
	"int32_t": "int32", "uint32_t": "uint32", "int64_t": "int64", "uint64_t": "uint64",
}

var (
	reComment = regexp.MustCompile(`(?s)/\*.*?\*/|//[^\n]*`)
	reFunc    = regexp.MustCompile(`(?m)^(?:RLAPI|RAYGUIAPI|B2_API) +([^;(]*?[ *])([A-Za-z0-9_]+)\(([^;]*)\);`)
	reStruct  = regexp.MustCompile(`(?s)typedef struct\s+[A-Za-z0-9_]+\s*\{(.*?)\}\s*([A-Za-z0-9_]+);`)
	reEnum    = regexp.MustCompile(`typedef enum\s*[A-Za-z0-9_]*\s*\{[^}]*\}\s*([A-Za-z0-9_]+);`)
	reAlias   = regexp.MustCompile(`(?m)^typedef ([A-Za-z0-9_]+) (\*?)([A-Za-z0-9_]+);`)
	reArray   = regexp.MustCompile(`^(\w+)\[(\w+)\]$`)
	reDefine  = regexp.MustCompile(`(?m)^#define (\w+) (\d+)$`)
	reFuncPtr = regexp.MustCompile(`\(\s*\*\s*(\w+)\s*\)\s*\(`)
)

func parseHeaders(paths []string) (*header, error) {
	h := &header{funcs: map[string]*cFunc{}, structs: map[string]*cStruct{}, alias: map[string]string{}}
	ptrAlias := map[string]cType{}
	defines := map[string]int{}
	var texts []string
	for _, p := range paths {
		b, err := os.ReadFile(p)
		if err != nil {
			return nil, err
		}
		t := reComment.ReplaceAllString(strings.ReplaceAll(string(b), "\r\n", "\n"), "")
		texts = append(texts, t)
		for _, m := range reDefine.FindAllStringSubmatch(t, -1) {
			defines[m[1]], _ = strconv.Atoi(m[2])
		}
		for _, m := range reEnum.FindAllStringSubmatch(t, -1) {
			if scalars[m[1]] == 0 { // bool is an enum only before C99
				h.alias[m[1]] = "int"
			}
		}
		for _, m := range reAlias.FindAllStringSubmatch(t, -1) {
			if m[2] != "" {
				ptrAlias[m[3]] = cType{name: m[1], stars: 1}
			} else {
				h.alias[m[3]] = m[1]
			}
		}
	}
	typ := func(s string) cType {
		t := cType{stars: strings.Count(s, "*")}
		var words []string
		for _, w := range strings.Fields(strings.ReplaceAll(s, "*", " ")) {
			switch w {
			case "const":
				t.konst = true
			case "struct":
			default:
				words = append(words, w)
			}
		}
		t.name = strings.Join(words, " ")
		if p, ok := ptrAlias[t.name]; ok {
			t.name, t.stars = p.name, t.stars+p.stars
		}
		for h.alias[t.name] != "" {
			t.name = h.alias[t.name]
		}
		return t
	}
	for _, t := range texts {
		for _, m := range reStruct.FindAllStringSubmatch(t, -1) {
			if h.structs[m[2]] != nil {
				continue
			}
			s := &cStruct{name: m[2]}
			for _, line := range strings.Split(m[1], ";") {
				line = strings.TrimSpace(line)
				if line == "" || strings.HasPrefix(line, "#") {
					continue
				}
				if m := reFuncPtr.FindStringSubmatch(line); m != nil {
					s.fields = append(s.fields, cField{name: m[1], typ: cType{name: "void", stars: 1}})
					continue
				}
				// "float m0, m4": the type is all but the last word of the first name
				names := strings.Split(line, ",")
				i := strings.LastIndexAny(names[0], " *")
				ft := typ(names[0][:i+1])
				names[0] = names[0][i+1:]
				for _, n := range names {
					f := cField{name: strings.TrimSpace(n), typ: ft}
					if a := reArray.FindStringSubmatch(f.name); a != nil {
						f.name = a[1]
						var err error
						if f.n, err = strconv.Atoi(a[2]); err != nil {
							if f.n = defines[a[2]]; f.n == 0 {
								f.n = -1 // not known, and so is the size of the struct
							}
						}
					}
					s.fields = append(s.fields, f)
				}
			}
			h.structs[s.name] = s
		}
	}
	for _, t := range texts {
		for _, m := range reFunc.FindAllStringSubmatch(t, -1) {
			f := &cFunc{name: m[2], ret: typ(m[1])}
			for _, p := range strings.Split(m[3], ",") {
				p = strings.TrimSpace(p)
				if p == "" || p == "void" {
					continue
				}
				if p == "..." {
					f.bad = "variadic"
					continue
				}
				i := strings.LastIndexAny(p, " *")
				if i < 0 {
					f.bad = "cannot parse " + p
					continue
				}
				f.params = append(f.params, cParam{name: p[i+1:], typ: typ(p[:i+1])})
			}
			h.funcs[f.name] = f
		}
	}
	return h, nil
}

// size is the size and alignment of a type, 0 if it is not known.
func (h *header) size(t cType) (size, align int) {
	if t.stars > 0 {
		return 4, 4
	}
	if n := scalars[t.name]; n != 0 {
		return n, n
	}
	s := h.structs[t.name]
	if s == nil {
		return 0, 0
	}
	align = 1
	for _, f := range s.fields {
		n, a := h.size(f.typ)
		if n == 0 || f.n < 0 {
			return 0, 0
		}
		align = max(align, a)
		size = (size+a-1)/a*a + n*max(f.n, 1)
	}
	return (size + align - 1) / align * align, align
}

func (h *header) goType(t cType) string {
	switch {
	case t.stars > 0:
		return "uint32"
	case goScalar[t.name] != "":
		return goScalar[t.name]
	default:
		return "c_" + t.name
	}
}

func (h *header) structDecl(name string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "type c_%s struct {\n", name)
	for _, f := range h.structs[name].fields {
		n := f.name
		if n == "type" {
			n = "_type"
		}
		if f.n > 0 {
			fmt.Fprintf(&b, "\t%s [%d]%s\n", n, f.n, h.goType(f.typ))
		} else {
			fmt.Fprintf(&b, "\t%s %s\n", n, h.goType(f.typ))
		}
	}
	b.WriteString("}\n")
	return b.String()
}
