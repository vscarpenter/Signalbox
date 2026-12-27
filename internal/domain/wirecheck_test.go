package domain

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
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

// registeredTypes returns the type of every entry, in the order of the registry.
func registeredTypes(registry WireRegistry) []reflect.Type {
	var types []reflect.Type
	for _, entry := range registry.Primitives {
		types = append(types, entry.Type)
	}
	for _, entry := range registry.Enums {
		types = append(types, entry.Type)
	}
	for _, entry := range registry.Structs {
		types = append(types, entry.Type)
	}
	return types
}

// typeProblems compares the exported types of the source with the registry,
// which has each type once. offWire holds the types that are left out on
// purpose, each with its reason.
func typeProblems(source declarations, registry WireRegistry, offWire map[string]string) []string {
	registered := map[string]bool{}
	var problems []string
	for _, entry := range registeredTypes(registry) {
		if registered[entry.Name()] {
			problems = append(problems, entry.Name()+" is in the registry twice")
		}
		registered[entry.Name()] = true
	}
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

// memberProblems checks that a generator that knows the registry can write the
// type of every member. A nil pointer is null and a slice is an array, so each
// can stand in front of a known type, and nothing else can.
func memberProblems(registry WireRegistry) []string {
	known := append(registeredTypes(registry), reflect.TypeFor[string](), reflect.TypeFor[bool](), reflect.TypeFor[int64]())
	var problems []string
	for _, entry := range registry.Structs {
		for field := range entry.Type.Fields() {
			inner := field.Type
			if inner.Kind() == reflect.Pointer || inner.Kind() == reflect.Slice {
				inner = inner.Elem()
			}
			if !slices.Contains(known, inner) {
				problems = append(problems, fmt.Sprintf("%s.%s has the type %s, want a registered type, string, bool or int64, a pointer to one or a list of them",
					entry.Type.Name(), field.Name, field.Type))
			}
		}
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

// What addShown puts behind the name of a nullable field.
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
			walk(reflect.ValueOf(sample), func(value reflect.Value) { addShown(value, shown) })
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
	return append(problems, enumCoverageProblems(registry.Enums, shown, notInJSON)...)
}

// enumCoverageProblems is the part of coverageProblems for the enum values. An
// entry of notInJSON that names no value is a problem too: its value was
// deleted or never existed, and no fixture would tell.
func enumCoverageProblems(enums []WireEnum, shown map[string]bool, notInJSON map[string]string) []string {
	var problems []string
	exists := map[string]bool{}
	for _, enum := range enums {
		for _, value := range enum.Values {
			what := enum.Type.Name() + " " + value
			exists[what] = true
			_, left := notInJSON[what]
			switch {
			case !shown[what] && !left:
				problems = append(problems, what+" is in no fixture")
			case shown[what] && left:
				problems = append(problems, what+" is in a fixture and on the list of values that cannot be in one")
			}
		}
	}
	for _, what := range slices.Sorted(maps.Keys(notInJSON)) {
		if !exists[what] {
			problems = append(problems, what+" is on the list of values that cannot be in a fixture and is in no enum")
		}
	}
	return problems
}

// addShown adds what value itself shows, without what is in it.
func addShown(value reflect.Value, shown map[string]bool) {
	switch value.Kind() {
	case reflect.String:
		shown[value.Type().Name()+" "+value.String()] = true
	case reflect.Struct:
		for field, member := range value.Fields() {
			if member.Kind() != reflect.Pointer {
				continue
			}
			state := withValue
			if member.IsNil() {
				state = asNull
			}
			shown[value.Type().Name()+"."+field.Name+state] = true
		}
	}
}

// walk calls visit for value and for everything in it.
func walk(value reflect.Value, visit func(reflect.Value)) {
	visit(value)
	switch value.Kind() {
	case reflect.Pointer:
		if !value.IsNil() {
			walk(value.Elem(), visit)
		}
	case reflect.Slice:
		for _, element := range value.Seq2() {
			walk(element, visit)
		}
	case reflect.Struct:
		for _, member := range value.Fields() {
			walk(member, visit)
		}
	}
}

// queuedProblems checks that no card in a sample is queued without an agent. By
// tasks/wire-contract-v1/lifecycle.md a new card starts at working, and only a
// report of a runner, which has a session, puts a card into the queue.
func queuedProblems(registry WireRegistry) []string {
	wrong := func(card TaskCard) bool { return card.Stage == TaskStageQueued && card.Agent == nil }
	var problems []string
	for _, entry := range registry.Structs {
		for _, name := range slices.Sorted(maps.Keys(entry.Samples)) {
			if slices.ContainsFunc(cardsIn(entry.Samples[name]), wrong) {
				problems = append(problems, entry.Type.Name()+"."+name+" has a card that is queued without an agent")
			}
		}
	}
	return problems
}

// cardsIn returns every task card in a sample, at any depth.
func cardsIn(sample any) []TaskCard {
	var cards []TaskCard
	walk(reflect.ValueOf(sample), func(value reflect.Value) {
		if value.Type() == reflect.TypeFor[TaskCard]() {
			cards = append(cards, value.Interface().(TaskCard))
		}
	})
	return cards
}
