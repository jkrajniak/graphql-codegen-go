package internal

import (
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"go/types"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerateKeepsEnumsInSchemaOrder(t *testing.T) {
	doc, err := LoadSchemas([]InputSchema{{
		SourcePath: "schema.graphql",
		Data:       "enum D { X }\nenum A { X }\nenum C { X }\nenum B { X }\n",
	}})
	require.NoError(t, err)

	decl := regexp.MustCompile(`type (Enum[A-D]) string`)
	for run := 0; run < 50; run++ {
		output := NewSTDOutput()
		require.NoError(t, NewGoGenerator(output, nil, "pkg").Generate(doc))

		var names []string
		for _, m := range decl.FindAllStringSubmatch(string(output.buff), -1) {
			names = append(names, m[1])
		}
		require.Equal(t, []string{"EnumD", "EnumA", "EnumC", "EnumB"}, names)
	}
}

func TestGenerateOmitsBuiltInTypes(t *testing.T) {
	doc, err := LoadSchemas([]InputSchema{{
		SourcePath: "schema.graphql",
		Data:       "type Person {\n  name: String!\n}\n",
	}})
	require.NoError(t, err)

	output := NewSTDOutput()
	require.NoError(t, NewGoGenerator(output, nil, "pkg").Generate(doc))

	assert.NotContains(t, string(output.buff), "__")
	assert.Contains(t, string(output.buff), "type Person struct")
}

// generate returns the generated code with runs of blanks collapsed by gofmt.
func generate(t *testing.T, schema string, entities []string) string {
	doc, err := LoadSchemas([]InputSchema{{SourcePath: "schema.graphql", Data: schema}})
	require.NoError(t, err)
	output := NewSTDOutput()
	require.NoError(t, NewGoGenerator(output, entities, "pkg").Generate(doc))
	code, err := format.Source(output.buff)
	require.NoError(t, err)

	// type-check, so references to undeclared types fail the test
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "models.go", code, 0)
	require.NoError(t, err)
	_, err = (&types.Config{}).Check("pkg", fset, []*ast.File{file}, nil)
	require.NoError(t, err)

	return regexp.MustCompile(`[ \t]+`).ReplaceAllString(string(code), " ")
}

func TestGenerateDeclaresCustomScalars(t *testing.T) {
	schema := "scalar DateTime\nscalar Unused\ntype Event {\n at: DateTime!\n end: DateTime\n}\n"

	code := generate(t, schema, []string{"Event"})

	assert.Contains(t, code, "type DateTime = interface{}")
	assert.NotContains(t, code, "Unused")
}

func TestGenerateDeclaresInterfaces(t *testing.T) {
	schema := "interface Node {\n id: ID!\n kind: Kind\n}\nenum Kind { A }\n" +
		"type User implements Node {\n id: ID!\n kind: Kind\n}\ntype Box {\n node: Node\n}\n"

	code := generate(t, schema, []string{"Box"})

	assert.Contains(t, code, "type Node struct {\n TypeName string `json:\"__typeName\"`\n Id string `json:\"id\"`\n Kind *EnumKind `json:\"kind\"`\n}")
}

func TestGenerateKeepsListNesting(t *testing.T) {
	code := generate(t, "type Grid {\n cells: [[Int!]!]!\n sparse: [[String]]\n}\n", nil)

	assert.Contains(t, code, "Cells [][]int64 ")
	assert.Contains(t, code, "Sparse [][]*string ")
}

// Fields with the same name in two embedded structs are ignored by encoding/json,
// so a union has to declare them itself.
func TestGenerateDeclaresFieldsSharedByUnionMembers(t *testing.T) {
	schema := "type User {\n id: ID!\n tags: [String!]\n name: String!\n}\n" +
		"type Bot {\n id: ID!\n tags: [String!]\n model: String!\n}\n" +
		"union Actor = User | Bot\n"

	code := generate(t, schema, nil)

	assert.Contains(t, code, "type Actor struct {\n TypeName string `json:\"__typeName\"`\n Id string `json:\"id\"`\n Tags []string `json:\"tags\"`\n User\n Bot\n}")
}

func TestGenerateReconcilesSharedUnionFieldTypes(t *testing.T) {
	schema := "type A {\n id: ID!\n size: Int!\n}\ntype B {\n id: ID\n size: String!\n}\nunion AB = A | B\n"

	code := generate(t, schema, nil)

	assert.Contains(t, code, "Id *string `json:\"id\"`\n Size interface{} `json:\"size\"`\n A\n B\n}")
}

func TestGenerateRenamesSharedUnionFieldsThatWouldClash(t *testing.T) {
	schema := "type User {\n name: String!\n}\n" +
		"type Post {\n user: ID!\n typeName: String!\n}\n" +
		"type Comment {\n user: ID!\n typeName: String!\n}\n" +
		"union Item = User | Post | Comment\n"

	code := generate(t, schema, nil)

	assert.Contains(t, code, "UserField string `json:\"user\"`\n TypeNameField string `json:\"typeName\"`\n User\n Post\n Comment\n}")
}
