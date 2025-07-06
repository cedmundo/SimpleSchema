package generator

import (
	"fmt"
	"strings"
)

// Generator transforms internal data to a plain string containg source code
type Generator interface {
	Generate(depth int) string
}

// Decl represents any declaration, including directives and macros
type Decl interface {
	Generator
	decl()
}

// Stmt represents any statement, including return, branches and conditions
type Stmt interface {
	Generator
	stmt()
}

// Attr represents any prefix attribute
type Attr interface {
	Generator
	attr()
}

// Expr represents both type and data expressions
type Expr interface {
	Generator
	expr()
}

// TypeOperator refers to a struct, union or enum operation
type TypeOperator string

const (
	// StructOperator renders the fields as struct
	StructOperator TypeOperator = "struct"
	// UnionOperator renders the fields as untagged union
	UnionOperator = "union"
	// EnumOperator renders the fields as enumerable values
	EnumOperator = "enum"
)

// File contains declarations
type File struct {
	Decls []Decl
}

// Generate get the code for each declaration and appends a new line
func (f *File) Generate(depth int) string {
	contents := &strings.Builder{}
	for _, decl := range f.Decls {
		line := decl.Generate(depth)
		contents.WriteString(line)
		contents.WriteRune('\n')
	}
	return contents.String()
}

// ModuleWard represents a ifdef,define,endif macro ward
type ModuleWard struct {
	Name  string
	Decls []Decl
}

func (m *ModuleWard) decl() {}

// Generate wraps the following declarations within the ifndef,endif
func (m *ModuleWard) Generate(depth int) string {
	contents := &strings.Builder{}
	contents.WriteString("#ifndef ")
	contents.WriteString(m.Name)
	contents.WriteString("\n")

	contents.WriteString("#define ")
	contents.WriteString(m.Name)
	contents.WriteString("\n")

	for _, decl := range m.Decls {
		line := decl.Generate(depth)
		contents.WriteString(line)
		contents.WriteRune('\n')
	}

	contents.WriteString("#endif /* ")
	contents.WriteString(m.Name)
	contents.WriteString(" */\n")
	return contents.String()
}

// Include represents an include directive
type Include struct {
	File     string
	Relative bool
}

func (i *Include) decl() {}

// Generate outputs include directive with double quotes or between <> if relative or not
func (i *Include) Generate(depth int) string {
	if i.Relative {
		return fmt.Sprintf(`#include "%s"`, i.File)
	}

	return fmt.Sprintf(`#include <%s>`, i.File)
}

// AttrList is a list containing individual attributes
type AttrList []Attr

// GenerateList makes an attribute list if available, otherwise returns an empty string
func (al AttrList) GenerateList() string {
	if len(al) == 0 {
		return ""
	}

	attrs := &strings.Builder{}
	for _, attr := range al {
		attrs.WriteString(attr.Generate(0))
		attrs.WriteString(" ")
	}

	return attrs.String()
}

// Param represents a param with name and type and optionally attributes
type Param struct {
	Attrs []Attr
	Name  Expr
	Type  Expr
}

// GenerateParam outputs the code for a single parameter
func (p *Param) GenerateParam() string {
	param := &strings.Builder{}
	param.WriteString(AttrList(p.Attrs).GenerateList())

	param.WriteString(p.Type.Generate(0))
	if p.Name != nil {
		param.WriteRune(' ')
		param.WriteString(p.Name.Generate(0))
	}

	return param.String()
}

// Prototype represents a prototype data (only type-name-args declaration)
type Prototype struct {
	Attrs  []Attr
	Type   Expr
	Name   Expr
	Params []Param
}

// GeneratePrototype outputs the code for the prototype only (without function body or trailing semicolon)
func (p *Prototype) GeneratePrototype(depth int) string {
	proto := &strings.Builder{}
	proto.WriteString(makeIndent(depth))
	proto.WriteString(AttrList(p.Attrs).GenerateList())
	proto.WriteString(p.Type.Generate(0))
	proto.WriteRune(' ')
	proto.WriteString(p.Name.Generate(0))
	proto.WriteRune('(')

	for i, param := range p.Params {
		if i != 0 {
			proto.WriteString(", ")
		}
		proto.WriteString(param.GenerateParam())
	}

	proto.WriteRune(')')
	return proto.String()
}

// PrototypeDecl represents an actual prototype in the file
type PrototypeDecl struct {
	Prototype Prototype
}

func (p *PrototypeDecl) decl() {}

func (p *PrototypeDecl) stmt() {}

// Generate outputs the prototype in the block
func (p *PrototypeDecl) Generate(depth int) string {
	return p.Prototype.GeneratePrototype(depth) + ";"
}

// Field represents a field within a struct or union
type Field struct {
	Attrs []Attr
	Type  Expr
	Name  Expr
	Value Expr
}

// Generate outputs the actual field with indentation
func (f *Field) GenerateField(depth int) string {
	field := &strings.Builder{}
	field.WriteString(makeIndent(depth))
	field.WriteString(AttrList(f.Attrs).GenerateList())

	if f.Type != nil {
		field.WriteString(f.Type.Generate(depth))
		field.WriteRune(' ')
	}

	field.WriteString(f.Name.Generate(depth))

	// only available if type is nil
	if f.Type == nil && f.Value != nil {
		field.WriteString(" = ")
		field.WriteString(f.Value.Generate(depth))
	}

	return field.String()
}

// FieldBlock is a list of fields
type FieldBlock []Field

// GenerateBlock returns the block wrapped on "{}" containing all fields
func (fb FieldBlock) GenerateBlock(depth int) string {
	block := &strings.Builder{}
	block.WriteRune('{')

	if len(fb) > 0 {
		block.WriteRune('\n')
	}

	for _, field := range fb {
		block.WriteString(field.GenerateField(depth + 1))
		block.WriteString(";\n")
	}

	block.WriteString(makeIndent(depth))
	block.WriteRune('}')
	return block.String()
}

// TypeExpr is an expression that can be used as type
type TypeExpr struct {
	Attrs    []Attr
	Operator TypeOperator
	Name     Expr
	Fields   []Field
}

func (s *TypeExpr) expr() {}

// Generate returns the equivalent code for a structure with fields
func (s *TypeExpr) Generate(depth int) string {
	expr := &strings.Builder{}
	expr.WriteString(makeIndent(depth))
	expr.WriteString(AttrList(s.Attrs).GenerateList())
	expr.WriteString(string(s.Operator))
	expr.WriteRune(' ')
	if s.Name != nil {
		expr.WriteString(s.Name.Generate(depth))
		expr.WriteRune(' ')
	}
	expr.WriteString(FieldBlock(s.Fields).GenerateBlock(depth))
	return expr.String()
}

// TypeDecl represents a struct declaration
type TypeDecl struct {
	Type TypeExpr
}

func (sd *TypeDecl) decl() {}

func (td *TypeDecl) stmt() {}

// Generates the struct expr with a trailing semicolon
func (sd *TypeDecl) Generate(depth int) string {
	return sd.Type.Generate(depth) + ";"
}

// TypedefDecl represents a typedef aliast of a type
type TypedefDecl struct {
	Name Expr
	Type TypeExpr
}

func (td *TypedefDecl) decl() {}

func (td *TypedefDecl) stmt() {}

// Generates the struct expr with a trailing semicolon
func (td *TypedefDecl) Generate(depth int) string {
	typedef := &strings.Builder{}
	typedef.WriteString("typedef ")
	typedef.WriteString(td.Type.Generate(depth))
	typedef.WriteString(td.Name.Generate(depth))
	return typedef.String() + ";"
}

// VariableDecl represents a standard type-name declaration with optional value
type VariableDecl struct {
	Attrs []Attr
	Type  Expr
	Name  Expr
	Value Expr
}

func (vd *VariableDecl) decl() {}

func (vd *VariableDecl) stmt() {}

// Generates the struct expr with a trailing semicolon
func (vd *VariableDecl) Generate(depth int) string {
	decl := &strings.Builder{}
	decl.WriteString(makeIndent(depth))
	decl.WriteString(AttrList(vd.Attrs).GenerateList())
	decl.WriteString(vd.Type.Generate(depth))
	decl.WriteRune(' ')
	decl.WriteString(vd.Name.Generate(depth))
	if vd.Value != nil {
		decl.WriteString(" = ")
		decl.WriteString(vd.Value.Generate(depth))
	}

	decl.WriteRune(';')
	return decl.String()
}

// Block is a list of fields
type StmtBlock []Stmt

// GenerateBlock returns the block wrapped on "{}" containing all fields
func (sb StmtBlock) GenerateBlock(depth int) string {
	block := &strings.Builder{}
	block.WriteRune('{')

	if len(sb) > 0 {
		block.WriteRune('\n')
	}

	for _, stmt := range sb {
		block.WriteString(stmt.Generate(depth + 1))
		block.WriteString("\n")
	}

	block.WriteString(makeIndent(depth))
	block.WriteRune('}')
	return block.String()
}

// FunctionDecl represents a prototype with its block
type FunctionDecl struct {
	Prototype Prototype
	Block     []Stmt
}

func (fd *FunctionDecl) decl() {}

func (fd *FunctionDecl) Generate(depth int) string {
	fn := &strings.Builder{}
	fn.WriteString(fd.Prototype.GeneratePrototype(depth))
	fn.WriteString(StmtBlock(fd.Block).GenerateBlock(depth))
	fn.WriteRune('\n')
	return fn.String()
}

// ExprStatement represents assignment, call, increment or decrement statements
type ExprStatement struct {
	Expr Expr
}

func (cs *ExprStatement) stmt() {}

func (cs *ExprStatement) Generate(depth int) string {
	expr := &strings.Builder{}
	expr.WriteString(makeIndent(depth))
	expr.WriteString(cs.Expr.Generate(depth))
	expr.WriteRune(';')
	return expr.String()
}

// ForStatement represents a for loop, supports omission of start, condition and post exprs
type ForStatement struct {
	Start     Expr
	Condition Expr
	Post      Expr
	Block     []Stmt
}

func (fs *ForStatement) stmt() {}

func (fs *ForStatement) Generate(depth int) string {
	expr := &strings.Builder{}
	expr.WriteString(makeIndent(depth))
	expr.WriteString("for (")
	if fs.Start != nil {
		expr.WriteString(fs.Start.Generate(0))
	}
	expr.WriteRune(';')

	if fs.Condition != nil {
		expr.WriteString(fs.Condition.Generate(0))
	}
	expr.WriteRune(';')

	if fs.Post != nil {
		expr.WriteString(fs.Post.Generate(0))
	}
	expr.WriteRune(')')

	block := StmtBlock(fs.Block)
	expr.WriteString(block.GenerateBlock(depth))
	expr.WriteRune('\n')
	return expr.String()
}

// IfBranch represents only the part if-cond-then
type IfBranch struct {
	Cond Expr
	Then []Stmt
}

// IfStetement represents branching statement
type IfStatement struct {
	Branches []IfBranch
	Else     []Stmt
}

func (is *IfStatement) stmt() {}

func (is *IfStatement) Generate(depth int) string {
	expr := &strings.Builder{}
	for i, branch := range is.Branches {
		if i == 0 {
			expr.WriteString(makeIndent(depth))
			expr.WriteString("if (")
		} else {
			expr.WriteString(" else if (")
		}

		expr.WriteString(branch.Cond.Generate(depth))
		expr.WriteRune(')')

		expr.WriteString(StmtBlock(branch.Then).GenerateBlock(depth))
	}

	if is.Else != nil {
		expr.WriteString(" else ")
		expr.WriteString(StmtBlock(is.Else).GenerateBlock(depth))
	}

	expr.WriteRune('\n')
	return expr.String()
}

// WrappedExpr represents a unary prefix and suffix expression
type WrappedExpr struct {
	Prefix  string
	Operand Expr
	Suffix  string
}

func (u *WrappedExpr) expr() {}

func (u *WrappedExpr) Generate(depth int) string {
	expr := &strings.Builder{}
	expr.WriteString(u.Prefix)
	expr.WriteString(u.Operand.Generate(depth))
	expr.WriteString(u.Suffix)
	return expr.String()
}

// InfixExpr represents a binary expression with infix operator
type InfixExpr struct {
	Left     Expr
	Right    Expr
	Operator string
}

func (b *InfixExpr) expr() {}

func (b *InfixExpr) Generate(depth int) string {
	expr := &strings.Builder{}
	expr.WriteString(b.Left.Generate(depth))
	expr.WriteRune(' ')
	expr.WriteString(b.Operator)
	expr.WriteRune(' ')
	expr.WriteString(b.Right.Generate(depth))
	return expr.String()
}

// SubscriptExpr represents a index subscript
type SubscriptExpr struct {
	Base       Expr
	Opening    rune
	Closing    rune
	Subscripts []Expr
}

func (i *SubscriptExpr) expr() {}

func (i *SubscriptExpr) Generate(depth int) string {
	expr := &strings.Builder{}
	expr.WriteString(i.Base.Generate(depth))
	expr.WriteRune(i.Opening)
	for i, subscript := range i.Subscripts {
		if i != 0 {
			expr.WriteRune(',')
		}
		expr.WriteString(subscript.Generate(depth))
	}

	expr.WriteRune(i.Closing)
	return expr.String()
}

// Value is a simple word with right space
type Value struct {
	Value string
}

func (w *Value) expr() {}

func (w *Value) Generate(depth int) string {
	expr := &strings.Builder{}
	expr.WriteString(w.Value)
	return expr.String()
}

// Const makes an expression with const prefix
func Const(expr Expr) Expr {
	return &WrappedExpr{Prefix: "const ", Operand: expr}
}

// Static makes an expression with static prefix
func Static(expr Expr) Expr {
	return &WrappedExpr{Prefix: "static ", Operand: expr}
}

// PtrTo makes adds a "*" to expr, i.e. "int*"
func PtrTo(expr Expr) Expr {
	return &WrappedExpr{Operand: expr, Suffix: "*"}
}

// GroupExpr wraps the given expression between "(" and ")"
func GroupExpr(expr Expr) Expr {
	return &WrappedExpr{Prefix: "(", Operand: expr, Suffix: ")"}
}

// UnaryDerefExpr prefixes an expr with "*", i.e. "*value"
func UnaryDerefExpr(expr Expr) Expr {
	return &WrappedExpr{Prefix: "*", Operand: expr}
}

// UnaryRefExpr prefixes an expr with "&", i.e. "&"
func UnaryRefExpr(expr Expr) Expr {
	return &WrappedExpr{Prefix: "&", Operand: expr}
}

// IndexExpr adds an index lookup to the given base expr
func IndexExpr(base, index Expr) Expr {
	return &SubscriptExpr{
		Base:       base,
		Subscripts: []Expr{index},
		Opening:    '[',
		Closing:    ']',
	}
}

// CallExpr adds a call with arguments suffix to the given base expr
func CallExpr(base Expr, args []Expr) Expr {
	return &SubscriptExpr{
		Base:       base,
		Subscripts: args,
		Opening:    '(',
		Closing:    ')',
	}
}

// PostIncrExpr makes an expression with "++" suffix
func PostIncrExpr(operand Expr) Expr {
	return &WrappedExpr{Operand: operand, Suffix: "++"}
}

// AssignExpr makes an expression with "=" infix.
func AssignExpr(assignee, assigned Expr) Expr {
	return &InfixExpr{Left: assignee, Operator: "=", Right: assigned}
}

func makeIndent(depth int) string {
	indent := &strings.Builder{}
	for range depth {
		indent.WriteString("  ")
	}

	return indent.String()
}
