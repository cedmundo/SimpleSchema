package generator

import (
	"testing"

	"github.com/stretchr/testify/require"
)

type mockDecl string

func (m mockDecl) decl() {}

func (m mockDecl) Generate(d int) string {
	return makeIndent(d) + string(m)
}

type mockStmt string

func (m mockStmt) stmt() {}

func (m mockStmt) Generate(d int) string {
	return makeIndent(d) + string(m)
}

type mockAttr string

func (m mockAttr) attr() {}

func (m mockAttr) Generate(d int) string {
	return string(m)
}

type mockExpr string

func (m mockExpr) expr() {}

func (m mockExpr) Generate(d int) string {
	return string(m)
}

func TestFile_Generate(t *testing.T) {
	cases := []struct {
		name           string
		file           *File
		depth          int
		expectedString string
	}{
		{
			name:           "empty file",
			file:           &File{},
			depth:          0,
			expectedString: "",
		},
		{
			name: "single statement",
			file: &File{
				Decls: []Decl{mockDecl("hello")},
			},
			depth:          0,
			expectedString: "hello\n",
		},
		{
			name: "statement with padding",
			file: &File{
				Decls: []Decl{
					mockDecl("statement"),
				},
			},
			depth:          1,
			expectedString: "  statement\n",
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			generated := tt.file.Generate(tt.depth)
			require.Equal(t, tt.expectedString, generated)
		})
	}
}

func TestModuleWard_Generate(t *testing.T) {
	cases := []struct {
		name           string
		module         *ModuleWard
		depth          int
		expectedString string
	}{
		{
			name:           "empty ward",
			module:         &ModuleWard{Name: "HELLO_H"},
			depth:          0,
			expectedString: "#ifndef HELLO_H\n#define HELLO_H\n#endif /* HELLO_H */\n",
		},
		{
			name:           "single statement ward",
			module:         &ModuleWard{Name: "HELLO_H", Decls: []Decl{mockDecl("hello")}},
			depth:          0,
			expectedString: "#ifndef HELLO_H\n#define HELLO_H\nhello\n#endif /* HELLO_H */\n",
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			actualString := tt.module.Generate(tt.depth)
			require.Equal(t, tt.expectedString, actualString)
		})
	}
}

func TestInclude_Generate(t *testing.T) {
	cases := []struct {
		name           string
		include        *Include
		depth          int
		expectedString string
	}{
		{
			name:           "empty include",
			include:        &Include{},
			depth:          0,
			expectedString: "#include <>",
		},
		{
			name: "non-relative include",
			include: &Include{
				File:     "hello.h",
				Relative: false,
			},
			depth:          0,
			expectedString: "#include <hello.h>",
		},
		{
			name: "relative include",
			include: &Include{
				File:     "hello.h",
				Relative: true,
			},
			depth:          0,
			expectedString: `#include "hello.h"`,
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			actualString := tt.include.Generate(tt.depth)
			require.Equal(t, tt.expectedString, actualString)
		})
	}
}

func TestAttrList_GenerateList(t *testing.T) {
	cases := []struct {
		name           string
		list           AttrList
		expectedString string
	}{
		{
			name:           "nil list",
			list:           nil,
			expectedString: "",
		},
		{
			name:           "empty list",
			list:           AttrList([]Attr{}),
			expectedString: "",
		},
		{
			name:           "single attribute",
			list:           AttrList([]Attr{mockAttr("example")}),
			expectedString: "example ",
		},
		{
			name:           "multiple attributes",
			list:           AttrList([]Attr{mockAttr("hello"), mockAttr("world")}),
			expectedString: "hello world ",
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			actualString := tt.list.GenerateList()
			require.Equal(t, tt.expectedString, actualString)
		})
	}
}

func TestParam_GenerateParam(t *testing.T) {
	cases := []struct {
		name           string
		param          *Param
		expectedString string
	}{
		{
			name:           "param with type",
			param:          &Param{Type: mockExpr("int")},
			expectedString: "int",
		},
		{
			name:           "param with name and type",
			param:          &Param{Name: mockExpr("x"), Type: mockExpr("int")},
			expectedString: "int x",
		},
		{
			name: "param with attributes, name and type",
			param: &Param{
				Attrs: []Attr{mockAttr("_Alignas(16)")},
				Name:  mockExpr("x"),
				Type:  mockExpr("int"),
			},
			expectedString: "_Alignas(16) int x",
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			actualString := tt.param.GenerateParam()
			require.Equal(t, tt.expectedString, actualString)
		})
	}
}

func TestPrototype_GeneratePrototype(t *testing.T) {
	cases := []struct {
		name           string
		proto          *Prototype
		depth          int
		expectedString string
	}{
		{
			name: "prototype with type and name, nil params",
			proto: &Prototype{
				Type:   mockExpr("int"),
				Name:   mockExpr("hello"),
				Params: nil,
			},
			depth:          0,
			expectedString: "int hello()",
		},
		{
			name: "prototype with type and name, empty params",
			proto: &Prototype{
				Type:   mockExpr("int"),
				Name:   mockExpr("hello"),
				Params: []Param{},
			},
			depth:          0,
			expectedString: "int hello()",
		},
		{
			name: "prototype with type and name, single param",
			proto: &Prototype{
				Type: mockExpr("int"),
				Name: mockExpr("hello"),
				Params: []Param{{
					Type: mockExpr("int"),
					Name: mockExpr("x"),
				}},
			},
			depth:          0,
			expectedString: "int hello(int x)",
		},
		{
			name: "prototype with type and name, multiple param",
			proto: &Prototype{
				Type: mockExpr("int"),
				Name: mockExpr("hello"),
				Params: []Param{
					{
						Type: mockExpr("int"),
						Name: mockExpr("x"),
					},
					{
						Type: mockExpr("int"),
						Name: mockExpr("y"),
					},
				},
			},
			depth:          0,
			expectedString: "int hello(int x, int y)",
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			actualString := tt.proto.GeneratePrototype(tt.depth)
			require.Equal(t, tt.expectedString, actualString)
		})
	}
}

func TestPrototypeDecl_Generate(t *testing.T) {
	decl := &PrototypeDecl{
		Prototype: Prototype{
			Attrs: []Attr{
				mockAttr("__attribute__(unused)"),
			},
			Name: mockExpr("hello"),
			Type: mockExpr("int"),
			Params: []Param{
				{
					Type: mockExpr("int"),
					Name: mockExpr("x"),
				},
			},
		},
	}

	actualString := decl.Generate(0)
	expectedString := "__attribute__(unused) int hello(int x);"
	require.Equal(t, expectedString, actualString)
}

func TestField_Generate(t *testing.T) {
	cases := []struct {
		name           string
		field          *Field
		depth          int
		expectedString string
	}{
		{
			name: "simple field",
			field: &Field{
				Type: mockExpr("int"),
				Name: mockExpr("x"),
			},
			depth:          0,
			expectedString: "int x",
		},
		{
			name: "field with attributes",
			field: &Field{
				Attrs: []Attr{mockAttr("__attr__")},
				Type:  mockExpr("int"),
				Name:  mockExpr("x"),
			},
			depth:          0,
			expectedString: "__attr__ int x",
		},
		{
			name: "field with attributes and depth",
			field: &Field{
				Attrs: []Attr{mockAttr("__attr__")},
				Type:  mockExpr("int"),
				Name:  mockExpr("x"),
			},
			depth:          1,
			expectedString: "  __attr__ int x",
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			actualString := tt.field.GenerateField(tt.depth)
			require.Equal(t, tt.expectedString, actualString)
		})
	}
}

func TestFieldBlock_GenerateBlock(t *testing.T) {
	cases := []struct {
		name           string
		block          FieldBlock
		depth          int
		expectedString string
	}{
		{
			name:           "nil block",
			block:          nil,
			depth:          0,
			expectedString: "{}",
		},
		{
			name:           "empty block",
			block:          FieldBlock([]Field{}),
			depth:          0,
			expectedString: "{}",
		},
		{
			name: "block with one field",
			block: FieldBlock([]Field{
				{
					Type: mockExpr("int"),
					Name: mockExpr("x"),
				},
			}),
			depth:          0,
			expectedString: "{\n  int x;\n}",
		},
		{
			name: "block with multiple fields",
			block: FieldBlock([]Field{
				{
					Type: mockExpr("int"),
					Name: mockExpr("x"),
				},
				{
					Type: mockExpr("int"),
					Name: mockExpr("y"),
				},
			}),
			depth:          0,
			expectedString: "{\n  int x;\n  int y;\n}",
		},
		{
			name: "block with multiple fields and ident",
			block: FieldBlock([]Field{
				{
					Type: mockExpr("int"),
					Name: mockExpr("x"),
				},
				{
					Type: mockExpr("int"),
					Name: mockExpr("y"),
				},
			}),
			depth:          1,
			expectedString: "{\n    int x;\n    int y;\n  }",
		},
		{
			name: "block with value fields",
			block: FieldBlock([]Field{
				{
					Name:  mockExpr("ZERO"),
					Value: mockExpr("0"),
				},
				{
					Name:  mockExpr("ONE"),
					Value: mockExpr("1"),
				},
			}),
			depth:          0,
			expectedString: "{\n  ZERO = 0;\n  ONE = 1;\n}",
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			actualString := tt.block.GenerateBlock(tt.depth)
			require.Equal(t, tt.expectedString, actualString)
		})
	}
}

func TestTypeExpr_Generate(t *testing.T) {
	cases := []struct {
		name           string
		decl           *TypeExpr
		depth          int
		expectedString string
	}{
		{
			name: "empty struct",
			decl: &TypeExpr{
				Operator: StructOperator,
			},
			depth:          0,
			expectedString: "struct {}",
		},
		{
			name: "empty union",
			decl: &TypeExpr{
				Operator: UnionOperator,
			},
			depth:          0,
			expectedString: "union {}",
		},
		{
			name: "empty enum",
			decl: &TypeExpr{
				Operator: EnumOperator,
			},
			depth:          0,
			expectedString: "enum {}",
		},
		{
			name: "struct with name but no fields",
			decl: &TypeExpr{
				Operator: StructOperator,
				Name:     mockExpr("s"),
			},
			depth:          0,
			expectedString: "struct s {}",
		},
		{
			name: "struct with name with single field",
			decl: &TypeExpr{
				Operator: StructOperator,
				Name:     mockExpr("s"),
				Fields: []Field{
					{
						Type: mockExpr("int"),
						Name: mockExpr("x"),
					},
				},
			},
			depth:          0,
			expectedString: "struct s {\n  int x;\n}",
		},
		{
			name: "struct with name with multiple fields",
			decl: &TypeExpr{
				Operator: StructOperator,
				Name:     mockExpr("s"),
				Fields: []Field{
					{
						Type: mockExpr("int"),
						Name: mockExpr("x"),
					},
					{
						Type: mockExpr("int"),
						Name: mockExpr("y"),
					},
				},
			},
			depth:          0,
			expectedString: "struct s {\n  int x;\n  int y;\n}",
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			actualString := tt.decl.Generate(tt.depth)
			require.Equal(t, tt.expectedString, actualString)
		})
	}
}

func TestTypeDecl_Generate(t *testing.T) {
	cases := []struct {
		name           string
		decl           *TypeDecl
		depth          int
		expectedString string
	}{
		{
			name: "empty struct",
			decl: &TypeDecl{TypeExpr{
				Operator: StructOperator,
			}},
			depth:          0,
			expectedString: "struct {};",
		},
		{
			name: "empty union",
			decl: &TypeDecl{TypeExpr{
				Operator: UnionOperator,
			}},
			depth:          0,
			expectedString: "union {};",
		},
		{
			name: "empty enum",
			decl: &TypeDecl{TypeExpr{
				Operator: EnumOperator,
			}},
			depth:          0,
			expectedString: "enum {};",
		},
		{
			name: "struct with name but no fields",
			decl: &TypeDecl{TypeExpr{
				Operator: StructOperator,
				Name:     mockExpr("s"),
			}},
			depth:          0,
			expectedString: "struct s {};",
		},
		{
			name: "struct with name with single field",
			decl: &TypeDecl{TypeExpr{
				Operator: StructOperator,
				Name:     mockExpr("s"),
				Fields: []Field{
					{
						Type: mockExpr("int"),
						Name: mockExpr("x"),
					},
				},
			}},
			depth:          0,
			expectedString: "struct s {\n  int x;\n};",
		},
		{
			name: "struct with name with multiple fields",
			decl: &TypeDecl{TypeExpr{
				Operator: StructOperator,
				Name:     mockExpr("s"),
				Fields: []Field{
					{
						Type: mockExpr("int"),
						Name: mockExpr("x"),
					},
					{
						Type: mockExpr("int"),
						Name: mockExpr("y"),
					},
				},
			}},
			depth:          0,
			expectedString: "struct s {\n  int x;\n  int y;\n};",
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			actualString := tt.decl.Generate(tt.depth)
			require.Equal(t, tt.expectedString, actualString)
		})
	}
}

func TestVariableDecl_Generate(t *testing.T) {
	cases := []struct {
		name           string
		decl           *VariableDecl
		depth          int
		expectedString string
	}{
		{
			name: "minimal decl",
			decl: &VariableDecl{
				Type: mockExpr("int"),
				Name: mockExpr("x"),
			},
			depth:          0,
			expectedString: "int x;",
		},
		{
			name: "decl with value",
			decl: &VariableDecl{
				Type:  mockExpr("int"),
				Name:  mockExpr("x"),
				Value: mockExpr("1"),
			},
			depth:          0,
			expectedString: "int x = 1;",
		},
		{
			name: "decl with attributes and value",
			decl: &VariableDecl{
				Attrs: []Attr{mockAttr("__attr")},
				Type:  mockExpr("int"),
				Name:  mockExpr("x"),
				Value: mockExpr("1"),
			},
			depth:          0,
			expectedString: "__attr int x = 1;",
		},
		{
			name: "indented decl with attributes and value",
			decl: &VariableDecl{
				Attrs: []Attr{mockAttr("__attr")},
				Type:  mockExpr("int"),
				Name:  mockExpr("x"),
				Value: mockExpr("1"),
			},
			depth:          1,
			expectedString: "  __attr int x = 1;",
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			actualString := tt.decl.Generate(tt.depth)
			require.Equal(t, tt.expectedString, actualString)
		})
	}
}

func TestStmtBlock_GenerateBlock(t *testing.T) {
	cases := []struct {
		name           string
		stmts          []Stmt
		depth          int
		expectedString string
	}{
		{
			name:           "empty block",
			stmts:          []Stmt{},
			depth:          0,
			expectedString: "{}",
		},
		{
			name: "single statement",
			stmts: []Stmt{
				mockStmt("statements"),
			},
			depth:          0,
			expectedString: "{\n  statements\n}",
		},
		{
			name: "multiple statements",
			stmts: []Stmt{
				mockStmt("a;"),
				mockStmt("b;"),
				mockStmt("c;"),
			},
			depth:          0,
			expectedString: "{\n  a;\n  b;\n  c;\n}",
		},
		{
			name: "multiple statements with indentation",
			stmts: []Stmt{
				mockStmt("a;"),
				mockStmt("b;"),
				mockStmt("c;"),
			},
			depth:          1,
			expectedString: "{\n    a;\n    b;\n    c;\n  }",
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			actualString := StmtBlock(tt.stmts).GenerateBlock(tt.depth)
			require.Equal(t, tt.expectedString, actualString)
		})
	}
}

func TestFunctionDecl_Generate(t *testing.T) {
	cases := []struct {
		name           string
		decl           *FunctionDecl
		depth          int
		expectedString string
	}{
		{
			name: "function with no statements",
			decl: &FunctionDecl{
				Prototype: Prototype{
					Type: mockExpr("void"),
					Name: mockExpr("test"),
				},
				Block: []Stmt{},
			},
			depth:          0,
			expectedString: "void test(){}\n",
		},
		{
			name: "function single statement",
			decl: &FunctionDecl{
				Prototype: Prototype{
					Type: mockExpr("void"),
					Name: mockExpr("test"),
				},
				Block: []Stmt{
					mockStmt("hello"),
				},
			},
			depth:          0,
			expectedString: "void test(){\n  hello\n}\n",
		},
		{
			name: "function multiple statements",
			decl: &FunctionDecl{
				Prototype: Prototype{
					Type: mockExpr("void"),
					Name: mockExpr("test"),
				},
				Block: []Stmt{
					mockStmt("hello"),
					mockStmt("world"),
				},
			},
			depth:          0,
			expectedString: "void test(){\n  hello\n  world\n}\n",
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			actualString := tt.decl.Generate(tt.depth)
			require.Equal(t, tt.expectedString, actualString)
		})
	}
}

func TestExprStatement_Generate(t *testing.T) {
	cases := []struct {
		name           string
		decl           *ExprStatement
		depth          int
		expectedString string
	}{
		{
			name: "call statement no args",
			decl: &ExprStatement{
				Expr: CallExpr(mockExpr("test"), []Expr{}),
			},
			depth:          0,
			expectedString: "test();",
		},
		{
			name: "increment statement",
			decl: &ExprStatement{
				Expr: PostIncrExpr(mockExpr("i")),
			},
			depth:          0,
			expectedString: "i++;",
		},
		{
			name: "assign statement",
			decl: &ExprStatement{
				Expr: AssignExpr(mockExpr("i"), mockExpr("1")),
			},
			depth:          0,
			expectedString: "i = 1;",
		},
		{
			name: "call statement with single arg",
			decl: &ExprStatement{
				Expr: CallExpr(mockExpr("test"), []Expr{
					mockExpr("1"),
				}),
			},
			depth:          0,
			expectedString: "test(1);",
		},
		{
			name: "call statement with multiple arg",
			decl: &ExprStatement{
				Expr: CallExpr(mockExpr("test"), []Expr{
					mockExpr("1"),
					mockExpr("2"),
				}),
			},
			depth:          0,
			expectedString: "test(1,2);",
		},
		{
			name: "call statement with multiple arg and indentation",
			decl: &ExprStatement{
				Expr: CallExpr(mockExpr("test"), []Expr{
					mockExpr("1"),
					mockExpr("2"),
				}),
			},
			depth:          1,
			expectedString: "  test(1,2);",
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			actualString := tt.decl.Generate(tt.depth)
			require.Equal(t, tt.expectedString, actualString)
		})
	}
}

func TestForStatement_Generate(t *testing.T) {
	cases := []struct {
		name           string
		decl           *ForStatement
		depth          int
		expectedString string
	}{
		{
			name:           "empty for statement",
			decl:           &ForStatement{},
			depth:          0,
			expectedString: "for (;;){}\n",
		},
		{
			name: "empty for statement with conditions",
			decl: &ForStatement{
				Start:     mockExpr("int i=0"),
				Condition: mockExpr("i<10"),
				Post:      mockExpr("i++"),
			},
			depth:          0,
			expectedString: "for (int i=0;i<10;i++){}\n",
		},
		{
			name: "for statement with block and conditions",
			decl: &ForStatement{
				Start:     mockExpr("int i=0"),
				Condition: mockExpr("i<10"),
				Post:      mockExpr("i++"),
				Block: []Stmt{
					mockStmt("some(i);"),
				},
			},
			depth:          0,
			expectedString: "for (int i=0;i<10;i++){\n  some(i);\n}\n",
		},
		{
			name: "for statement with block, conditions and identation",
			decl: &ForStatement{
				Start:     mockExpr("int i=0"),
				Condition: mockExpr("i<10"),
				Post:      mockExpr("i++"),
				Block: []Stmt{
					mockStmt("some(i);"),
				},
			},
			depth:          1,
			expectedString: "  for (int i=0;i<10;i++){\n    some(i);\n  }\n",
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			actualString := tt.decl.Generate(tt.depth)
			require.Equal(t, tt.expectedString, actualString)
		})
	}
}

func TestIfStatement_Generate(t *testing.T) {
	cases := []struct {
		name           string
		decl           *IfStatement
		depth          int
		expectedString string
	}{
		{
			name: "if statement with single condition",
			decl: &IfStatement{
				Branches: []IfBranch{{Cond: mockExpr("1")}},
			},
			depth:          0,
			expectedString: "if (1){}\n",
		},
		{
			name: "if statement with block",
			decl: &IfStatement{
				Branches: []IfBranch{
					{
						Cond: mockExpr("1"),
						Then: []Stmt{
							mockStmt("test();"),
						},
					},
				},
			},
			depth:          0,
			expectedString: "if (1){\n  test();\n}\n",
		},
		{
			name: "if statement with single elif",
			decl: &IfStatement{
				Branches: []IfBranch{
					{
						Cond: mockExpr("1"),
						Then: []Stmt{
							mockStmt("test1();"),
						},
					},
					{
						Cond: mockExpr("2"),
						Then: []Stmt{
							mockStmt("test2();"),
						},
					},
				},
			},
			depth:          0,
			expectedString: "if (1){\n  test1();\n} else if (2){\n  test2();\n}\n",
		},
		{
			name: "if statement with multiple elifs",
			decl: &IfStatement{
				Branches: []IfBranch{
					{
						Cond: mockExpr("1"),
						Then: []Stmt{
							mockStmt("test1();"),
						},
					},
					{
						Cond: mockExpr("2"),
						Then: []Stmt{
							mockStmt("test2();"),
						},
					},
					{
						Cond: mockExpr("3"),
						Then: []Stmt{
							mockStmt("test3();"),
						},
					},
				},
			},
			depth:          0,
			expectedString: "if (1){\n  test1();\n} else if (2){\n  test2();\n} else if (3){\n  test3();\n}\n",
		},
		{
			name: "if statement with multiple elifs and else block",
			decl: &IfStatement{
				Branches: []IfBranch{
					{
						Cond: mockExpr("1"),
						Then: []Stmt{
							mockStmt("test1();"),
						},
					},
					{
						Cond: mockExpr("2"),
						Then: []Stmt{
							mockStmt("test2();"),
						},
					},
					{
						Cond: mockExpr("3"),
						Then: []Stmt{
							mockStmt("test3();"),
						},
					},
				},
				Else: []Stmt{
					mockStmt("else_code();"),
				},
			},
			depth:          0,
			expectedString: "if (1){\n  test1();\n} else if (2){\n  test2();\n} else if (3){\n  test3();\n} else {\n  else_code();\n}\n",
		},
		{
			name: "if statement with multiple elifs, else block and indentation",
			decl: &IfStatement{
				Branches: []IfBranch{
					{
						Cond: mockExpr("1"),
						Then: []Stmt{
							mockStmt("test1();"),
						},
					},
					{
						Cond: mockExpr("2"),
						Then: []Stmt{
							mockStmt("test2();"),
						},
					},
					{
						Cond: mockExpr("3"),
						Then: []Stmt{
							mockStmt("test3();"),
						},
					},
				},
				Else: []Stmt{
					mockStmt("else_code();"),
				},
			},
			depth:          1,
			expectedString: "  if (1){\n    test1();\n  } else if (2){\n    test2();\n  } else if (3){\n    test3();\n  } else {\n    else_code();\n  }\n",
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			actualString := tt.decl.Generate(tt.depth)
			require.Equal(t, tt.expectedString, actualString)
		})
	}
}
