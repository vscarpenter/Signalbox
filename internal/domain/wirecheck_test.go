package domain

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// The functions here check a registry and the source of a package against the
// rules of the wire contract. Each returns one text for each problem, which
// names the type, member or value. registry_test.go shows that each finds a bad
// input, and then runs it on this package.

// declarations is what the source of a package declares.
type declarations struct {
	types     []string // the exported ones
	constants []constant
}

// constant is a constant whose type or value may be missing in the source.
type constant struct {
	name, typeName, value string
}

// declarationsIn reads the Go files of a directory without its tests.
func declarationsIn(dir fs.FS) (declarations, error) {
	var found declarations
	names, err := fs.Glob(dir, "*.go")
	if err != nil {
		return found, err
	}
	for _, name := range names {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		src, err := fs.ReadFile(dir, name)
		if err != nil {
			return found, err
		}
		file, err := parser.ParseFile(token.NewFileSet(), name, src, parser.SkipObjectResolution)
		if err != nil {
			return found, err
		}
		found.addFile(file)
	}
	return found, nil
}

func (d *declarations) addFile(file *ast.File) {
	for _, decl := range file.Decls {
		group, ok := decl.(*ast.GenDecl)
		if !ok {
			continue
		}
		for _, spec := range group.Specs {
			switch spec := spec.(type) {
			case *ast.TypeSpec:
				if spec.Name.IsExported() {
					d.types = append(d.types, spec.Name.Name)
				}
			case *ast.ValueSpec:
				if group.Tok == token.CONST {
					d.addConstants(spec)
				}
			}
		}
	}
}

func (d *declarations) addConstants(spec *ast.ValueSpec) {
	for i, name := range spec.Names {
		found := constant{name: name.Name}
		if typeName, ok := spec.Type.(*ast.Ident); ok {
			found.typeName = typeName.Name
		}
		if i < len(spec.Values) {
			if literal, ok := spec.Values[i].(*ast.BasicLit); ok && literal.Kind == token.STRING {
				found.value, _ = strconv.Unquote(literal.Value) // the parser has checked the literal
			}
		}
		d.constants = append(d.constants, found)
	}
}

// typeProblems compares the exported types of the source with the registry.
// offWire holds the types that are left out on purpose, each with its reason.
func typeProblems(source declarations, registry WireRegistry, offWire map[string]string) []string {
	registered := map[string]bool{}
	for _, entry := range registry.Primitives {
		registered[entry.Type.Name()] = true
	}
	for _, entry := range registry.Enums {
		registered[entry.Type.Name()] = true
	}
	for _, entry := range registry.Structs {
		registered[entry.Type.Name()] = true
	}
	var problems []string
	for _, name := range source.types {
		_, left := offWire[name]
		switch {
		case registered[name] && left:
			problems = append(problems, name+" is in the registry and on the list of types off the wire")
		case !registered[name] && !left:
			problems = append(problems, name+" is neither in the registry nor on the list of types off the wire")
		}
	}
	for name := range offWire {
		if !slices.Contains(source.types, name) {
			problems = append(problems, name+" is on the list of types off the wire and does not exist")
		}
	}
	slices.Sort(problems)
	return problems
}

// enumProblems compares the constants of the source with the values of the
// enums. An exported constant must have a type that is written out, because
// one without it in a list of enum constants is a plain string.
func enumProblems(source declarations, registry WireRegistry) []string {
	var problems []string
	for _, enum := range registry.Enums {
		var declared []string
		for _, c := range source.constants {
			if c.typeName == enum.Type.Name() {
				declared = append(declared, c.value)
			}
		}
		for _, problem := range valueProblems(declared, enum.Values) {
			problems = append(problems, enum.Type.Name()+": "+problem)
		}
	}
	for _, c := range source.constants {
		if token.IsExported(c.name) && c.typeName == "" {
			problems = append(problems, c.name+": the exported constant has no type")
		}
	}
	return problems
}

// valueProblems compares the values of the constants of one enum with those in
// the registry.
func valueProblems(declared, registered []string) []string {
	var problems []string
	for _, value := range declared {
		if !slices.Contains(registered, value) {
			problems = append(problems, fmt.Sprintf("the constant for %q is not in the registry", value))
		}
	}
	for _, value := range registered {
		if !slices.Contains(declared, value) {
			problems = append(problems, fmt.Sprintf("the registry has %q and no constant does", value))
		}
	}
	if len(problems) == 0 && !slices.Equal(declared, registered) {
		problems = append(problems, fmt.Sprintf("the registry has %q, want the order of the constants, %q", registered, declared))
	}
	return problems
}

var memberName = regexp.MustCompile(`^[a-z][a-zA-Z0-9]*$`)

// tagProblems checks that the tag of every field is a member name and nothing else.
func tagProblems(registry WireRegistry) []string {
	var problems []string
	for _, entry := range registry.Structs {
		for field := range entry.Type.Fields() {
			if tag := field.Tag.Get("json"); !memberName.MatchString(tag) {
				problems = append(problems, fmt.Sprintf("%s.%s: the json tag is %q, want a camelCase name without an option",
					entry.Type.Name(), field.Name, tag))
			}
		}
	}
	return problems
}

// listProblems encodes each struct with nil lists and with empty ones, and
// checks that both give an empty array.
func listProblems(registry WireRegistry, options ...json.Options) []string {
	var problems []string
	for _, entry := range registry.Structs {
		withNil, withEmpty := reflect.New(entry.Type).Elem(), reflect.New(entry.Type).Elem()
		var lists []string
		for field := range entry.Type.Fields() {
			switch {
			case field.Type.Kind() == reflect.Slice:
				withEmpty.FieldByIndex(field.Index).Set(reflect.MakeSlice(field.Type, 0, 0))
				lists = append(lists, field.Tag.Get("json"))
			case field.Type.Kind() == reflect.Pointer && field.Type.Elem().Kind() == reflect.Slice:
				lists = append(lists, field.Tag.Get("json"))
			}
		}
		for state, value := range map[string]reflect.Value{"nil": withNil, "empty": withEmpty} {
			for _, list := range lists {
				if got := encodedMember(value.Interface(), list, options...); got != "[]" {
					problems = append(problems, fmt.Sprintf("%s.%s: a list that is %s encodes as %s, want []",
						entry.Type.Name(), list, state, got))
				}
			}
		}
	}
	slices.Sort(problems)
	return problems
}

// encodedMember returns the JSON of one member of value, or the error.
func encodedMember(value any, member string, options ...json.Options) string {
	text, err := json.Marshal(value, options...)
	if err != nil {
		return err.Error()
	}
	var members map[string]jsontext.Value
	if err := json.Unmarshal(text, &members); err != nil {
		return err.Error()
	}
	return string(members[member])
}

// What coverageProblems and addShown put behind the name of a nullable field.
const (
	asNull    = " as null"
	withValue = " with a value"
)

// coverageProblems checks that the samples show every nullable field as null
// and with a value, and every enum value. notInJSON holds the enum values that
// no sample can show, as "ErrorCode NOT_FOUND", each with its reason.
func coverageProblems(registry WireRegistry, notInJSON map[string]string) []string {
	shown := map[string]bool{}
	for _, entry := range registry.Structs {
		for _, sample := range entry.Samples {
			addShown(reflect.ValueOf(sample), shown)
		}
	}
	var problems []string
	for _, entry := range registry.Structs {
		for field := range entry.Type.Fields() {
			for _, state := range []string{asNull, withValue} {
				what := entry.Type.Name() + "." + field.Name + state
				if field.Type.Kind() == reflect.Pointer && !shown[what] {
					problems = append(problems, what+" is in no fixture")
				}
			}
		}
	}
	for _, enum := range registry.Enums {
		for _, value := range enum.Values {
			what := enum.Type.Name() + " " + value
			_, left := notInJSON[what]
			switch {
			case !shown[what] && !left:
				problems = append(problems, what+" is in no fixture")
			case shown[what] && left:
				problems = append(problems, what+" is in a fixture and on the list of values that cannot be in one")
			}
		}
	}
	return problems
}

// addShown adds what value and everything in it show.
func addShown(value reflect.Value, shown map[string]bool) {
	switch value.Kind() {
	case reflect.Pointer:
		if !value.IsNil() {
			addShown(value.Elem(), shown)
		}
	case reflect.Slice:
		for _, element := range value.Seq2() {
			addShown(element, shown)
		}
	case reflect.String:
		shown[value.Type().Name()+" "+value.String()] = true
	case reflect.Struct:
		for field, member := range value.Fields() {
			if member.Kind() == reflect.Pointer {
				state := withValue
				if member.IsNil() {
					state = asNull
				}
				shown[value.Type().Name()+"."+field.Name+state] = true
			}
			addShown(member, shown)
		}
	}
}
