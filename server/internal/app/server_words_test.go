package app

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// The server writes its messages in English, and the browser puts them into
// the reader's language: it knows each by its words, with a {name} for each
// part that varies. The list is read out of this source, so a new message is
// ready to translate as soon as it is written. After adding or rewording one:
//
//	UPDATE_WORDS=1 go test ./internal/app -run TestServerWords

const serverWordsFile = "../../../web/src/i18n/server.ts"

// spokenPackages are the ones whose plain errors reach people, inside a
// message or as one. Elsewhere an error is for the log.
var spokenPackages = map[string]bool{
	"meta": true, "formula": true, "forms": true, "jobs": true, "connections": true, "records": true,
	"objects": true, "importer": true, "filestore": true, "email": true, "auth": true, "plugins": true, "pluginrun": true,
}

func TestServerWords(t *testing.T) {
	words := map[string]string{}
	taken := map[string]string{}
	for _, text := range serverMessages(t) {
		key := "server." + slug(text)
		for i := 2; taken[key] != "" && taken[key] != text; i++ {
			key = "server." + slug(text) + strconv.Itoa(i)
		}
		taken[key] = text
		words[key] = text
	}
	keys := make([]string, 0, len(words))
	for key := range words {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	var out strings.Builder
	out.WriteString("import type { Words } from '../types.ts'\n\n/** What the server says, in English. Written by its TestServerWords: don't\n *  edit it here. */\nexport const server: Words = {\n")
	for _, key := range keys {
		fmt.Fprintf(&out, "  '%s': '%s',\n", key, strings.NewReplacer(`\`, `\\`, `'`, `\'`, "\n", `\n`).Replace(words[key]))
	}
	out.WriteString("}\n")
	if os.Getenv("UPDATE_WORDS") != "" {
		if err := os.WriteFile(serverWordsFile, []byte(out.String()), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	have, err := os.ReadFile(serverWordsFile)
	if err != nil {
		t.Fatal(err)
	}
	if string(have) != out.String() {
		t.Error("the server's messages have changed: run UPDATE_WORDS=1 go test ./internal/app -run TestServerWords")
	}
}

var notWord = regexp.MustCompile(`[^A-Za-z0-9]+`)

// slug names a message by its first words.
func slug(text string) string {
	plain := regexp.MustCompile(`\{\w+\}|['’]`).ReplaceAllString(text, "")
	parts := strings.Fields(notWord.ReplaceAllString(plain, " "))
	if len(parts) > 6 {
		parts = parts[:6]
	}
	for i, part := range parts {
		part = strings.ToLower(part)
		if i > 0 {
			part = strings.ToUpper(part[:1]) + part[1:]
		}
		parts[i] = part
	}
	return strings.Join(parts, "")
}

func serverMessages(t *testing.T) []string {
	t.Helper()
	found := map[string]bool{}
	files := token.NewFileSet()
	packages := map[string][]*ast.File{}
	err := filepath.WalkDir("..", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") || strings.Contains(path, "dbtest") {
			return err
		}
		file, err := parser.ParseFile(files, path, nil, 0)
		packages[filepath.Dir(path)] = append(packages[filepath.Dir(path)], file)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, sources := range packages {
		constants := map[string]string{}
		for _, file := range sources {
			ast.Inspect(file, func(n ast.Node) bool {
				if spec, ok := n.(*ast.ValueSpec); ok {
					for i, name := range spec.Names {
						if i < len(spec.Values) {
							if lit, ok := spec.Values[i].(*ast.BasicLit); ok && lit.Kind == token.STRING {
								constants[name.Name], _ = strconv.Unquote(lit.Value)
							}
						}
					}
				}
				return true
			})
		}
		add := func(expr ast.Expr) {
			m := message{constants: constants, used: map[string]int{}}
			text := strings.TrimSpace(m.read(expr))
			if letters := regexp.MustCompile(`\{\w+\}`).ReplaceAllString(text, ""); m.literal && regexp.MustCompile(`[A-Za-z]{2}.*[A-Za-z]{2}`).MatchString(letters) {
				found[text] = true
			}
		}
		for _, file := range sources {
			spoken := spokenPackages[file.Name.Name]
			ast.Inspect(file, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.CallExpr:
					switch name := callee(n); {
					case (name == "api.Fail" || name == "Fail") && len(n.Args) == 2:
						add(n.Args[1])
					case name == "phrase" && len(n.Args) > 0:
						add(n.Args[0])
					case spoken && name == "errors.New" && len(n.Args) == 1:
						add(n.Args[0])
					case name == "api.BadRequest" || name == "BadRequest" || spoken && name == "fmt.Errorf":
						add(n)
					}
				case *ast.CompositeLit:
					kind := ""
					switch of := n.Type.(type) {
					case *ast.Ident:
						kind = of.Name
					case *ast.SelectorExpr:
						kind = of.Sel.Name
					}
					if kind != "FieldError" && kind != "Abort" && kind != "DecodeError" && !(kind == "Error" && spoken) {
						return true
					}
					for _, element := range n.Elts {
						if pair, ok := element.(*ast.KeyValueExpr); !ok {
							add(element)
						} else if key, ok := pair.Key.(*ast.Ident); ok && (key.Name == "Message" || key.Name == "Reason") {
							add(pair.Value)
						}
					}
				}
				return true
			})
		}
	}
	// The parts a message fills in that are words themselves: what a field is,
	// and what someone tried to do with it.
	for _, part := range []string{"encrypted", "a repeating section", "filter on", "sort by", "summarize by", "total"} {
		found[part] = true
	}
	// The jobs that come with the app, whose names are read on a screen.
	for _, file := range packages[filepath.Join("..", "serve")] {
		ast.Inspect(file, func(n ast.Node) bool {
			pair, ok := n.(*ast.KeyValueExpr)
			if !ok {
				return true
			}
			key, _ := pair.Key.(*ast.Ident)
			lit, _ := pair.Value.(*ast.BasicLit)
			if key != nil && lit != nil && (key.Name == "Name" || key.Name == "Description") {
				if text, err := strconv.Unquote(lit.Value); err == nil {
					found[text] = true
				}
			}
			return true
		})
	}
	all := make([]string, 0, len(found))
	for text := range found {
		all = append(all, text)
	}
	sort.Strings(all)
	return all
}

func callee(call *ast.CallExpr) string {
	switch fun := call.Fun.(type) {
	case *ast.Ident:
		return fun.Name
	case *ast.SelectorExpr:
		if on, ok := fun.X.(*ast.Ident); ok {
			return on.Name + "." + fun.Sel.Name
		}
		return "." + fun.Sel.Name
	}
	return ""
}

// message reads a string expression as words with {names} in them.
type message struct {
	constants map[string]string
	used      map[string]int
	literal   bool
}

var verb = regexp.MustCompile(`%[-+# 0-9.]*[a-zA-Z%]`)

func (m *message) read(expr ast.Expr) string {
	switch e := expr.(type) {
	case *ast.BasicLit:
		if text, err := strconv.Unquote(e.Value); err == nil && e.Kind == token.STRING {
			m.literal = true
			return text
		}
	case *ast.ParenExpr:
		return m.read(e.X)
	case *ast.BinaryExpr:
		return m.read(e.X) + m.read(e.Y)
	case *ast.Ident:
		if text, ok := m.constants[e.Name]; ok {
			m.literal = true
			return text
		}
	case *ast.CallExpr:
		if name := callee(e); (name == "fmt.Sprintf" || name == "fmt.Errorf" || name == "api.BadRequest" || name == "BadRequest") && len(e.Args) > 0 {
			format, next := m.read(e.Args[0]), 1
			return verb.ReplaceAllStringFunc(format, func(v string) string {
				if v == "%%" {
					return "%"
				}
				if next >= len(e.Args) {
					return v
				}
				next++
				if strings.HasSuffix(v, "q") {
					return `"` + m.name(e.Args[next-1]) + `"`
				}
				return m.name(e.Args[next-1])
			})
		}
	}
	return m.name(expr)
}

// name is what a varying part is called, after what it is in the source.
func (m *message) name(expr ast.Expr) string {
	name := "value"
	ast.Inspect(expr, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && id.Name != "Error" && id.Name != "String" && id.Name != "Join" {
			name = id.Name
		}
		return true
	})
	name = strings.ToLower(name[:1]) + name[1:]
	m.used[name]++
	if n := m.used[name]; n > 1 {
		name += strconv.Itoa(n)
	}
	return "{" + name + "}"
}
