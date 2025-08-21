package parser

import (
	"testing"

	"github.com/cedmundo/SimpleSchema/lexer"
	"github.com/stretchr/testify/assert"
)

func TestParser_parseModuleDecl(t *testing.T) {
	cases := []struct {
		name     string
		source   string
		wantDecl Decl
		wantErr  error
	}{
		{
			name:   "parses module declaration with meta",
			source: "module example meta good()",
			wantDecl: &ModuleDecl{
				Name: lexer.Token{
					Tag:   lexer.TokenTagWord,
					Value: "example",
					Loc:   lexer.Location{Col: 7},
				},
				Meta: &MetaCall{
					Base: &IdentExpr{
						Value: lexer.Token{
							Tag:   lexer.TokenTagWord,
							Value: "good",
							Loc:   lexer.Location{Col: 20},
						},
					},
					Args: []Expr{},
				},
			},
		},
		{
			name:   "parses module declaration without meta",
			source: "module example",
			wantDecl: &ModuleDecl{
				Name: lexer.Token{
					Tag:   lexer.TokenTagWord,
					Value: "example",
					Loc:   lexer.Location{Col: 7},
				},
			},
		},
		{
			name:    "fails to parse an invalid module(1)",
			source:  "module 1",
			wantErr: ErrUnexpectedToken,
		},
		{
			name:    "fails to parse an invalid module(2)",
			source:  "module",
			wantErr: ErrUnexpectedToken,
		},
		{
			name:    "fails to parse an invalid module(2)",
			source:  "12",
			wantErr: ErrWasExpectingModuleDecl,
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			p := NewFromString("", tt.source)
			actualDecl, actualErr := p.parseModuleDecl()
			if tt.wantErr != nil {
				assert.ErrorIs(t, actualErr, tt.wantErr)
			} else {
				assert.NoError(t, actualErr)
				assert.Equal(t, tt.wantDecl, actualDecl)
			}
		})
	}
}

func TestParser_parseImportDecl(t *testing.T) {
	cases := []struct {
		name     string
		source   string
		wantDecl Decl
		wantErr  error
	}{
		{
			name:   "parses import declaration with multiple path and meta",
			source: "import a.b meta c()",
			wantDecl: &ImportDecl{
				Path: []lexer.Token{
					{
						Tag:   lexer.TokenTagWord,
						Value: "a",
						Loc:   lexer.Location{Col: 7},
					},
					{
						Tag:   lexer.TokenTagWord,
						Value: "b",
						Loc:   lexer.Location{Col: 9},
					},
				},
				Meta: &MetaCall{
					Base: &IdentExpr{
						Value: lexer.Token{
							Tag:   lexer.TokenTagWord,
							Value: "c",
							Loc:   lexer.Location{Col: 16},
						},
					},
					Args: []Expr{},
				},
			},
		},
		{
			name:   "parses import declaration with single path and meta",
			source: "import a meta c()",
			wantDecl: &ImportDecl{
				Path: []lexer.Token{
					{
						Tag:   lexer.TokenTagWord,
						Value: "a",
						Loc:   lexer.Location{Col: 7},
					},
				},
				Meta: &MetaCall{
					Base: &IdentExpr{
						Value: lexer.Token{
							Tag:   lexer.TokenTagWord,
							Value: "c",
							Loc:   lexer.Location{Col: 14},
						},
					},
					Args: []Expr{},
				},
			},
		},
		{
			name:   "parses import declaration with single path and without meta",
			source: "import a",
			wantDecl: &ImportDecl{
				Path: []lexer.Token{
					{
						Tag:   lexer.TokenTagWord,
						Value: "a",
						Loc:   lexer.Location{Col: 7},
					},
				},
			},
		},
		{
			name:    "fails to parse an invalid import(1)",
			source:  "import a.",
			wantErr: ErrUnexpectedToken,
		},
		{
			name:    "fails to parse an invalid import(2)",
			source:  "import 1",
			wantErr: ErrUnexpectedToken,
		},
		{
			name:    "fails to parse an invalid import(3)",
			source:  "import",
			wantErr: ErrUnexpectedToken,
		},
		{
			name:    "fails to parse an invalid import(4)",
			source:  "12",
			wantErr: ErrWasExpectingImportDecl,
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			p := NewFromString("", tt.source)
			actualDecl, actualErr := p.parseImportDecl()
			if tt.wantErr != nil {
				assert.ErrorIs(t, actualErr, tt.wantErr)
			} else {
				assert.NoError(t, actualErr)
				assert.Equal(t, tt.wantDecl, actualDecl)
			}
		})
	}
}

func TestParser_parseTypeDecl(t *testing.T) {
	cases := []struct {
		name     string
		source   string
		wantDecl Decl
		wantErr  error
	}{
		{
			name:   "parses type declaration with meta",
			source: "type a b meta c()",
			wantDecl: &TypeDecl{
				Name: lexer.Token{
					Tag:   lexer.TokenTagWord,
					Value: "a",
					Loc:   lexer.Location{Col: 5},
				},
				Shape: &IdentExpr{
					Value: lexer.Token{
						Tag:   lexer.TokenTagWord,
						Value: "b",
						Loc:   lexer.Location{Col: 7},
					},
				},
				Meta: &MetaCall{
					Base: &IdentExpr{
						Value: lexer.Token{
							Tag:   lexer.TokenTagWord,
							Value: "c",
							Loc:   lexer.Location{Col: 14},
						},
					},
					Args: []Expr{},
				},
			},
		},
		{
			name:   "parses type declaration without meta",
			source: "type a b",
			wantDecl: &TypeDecl{
				Name: lexer.Token{
					Tag:   lexer.TokenTagWord,
					Value: "a",
					Loc:   lexer.Location{Col: 5},
				},
				Shape: &IdentExpr{
					Value: lexer.Token{
						Tag:   lexer.TokenTagWord,
						Value: "b",
						Loc:   lexer.Location{Col: 7},
					},
				},
			},
		},
		{
			name:   "parses type declaration without meta and shape",
			source: "type a",
			wantDecl: &TypeDecl{
				Name: lexer.Token{
					Tag:   lexer.TokenTagWord,
					Value: "a",
					Loc:   lexer.Location{Col: 5},
				},
			},
		},
		{
			name:   "parses type declaration without shape but with meta",
			source: "type a meta c()",
			wantDecl: &TypeDecl{
				Name: lexer.Token{
					Tag:   lexer.TokenTagWord,
					Value: "a",
					Loc:   lexer.Location{Col: 5},
				},
				Meta: &MetaCall{
					Base: &IdentExpr{
						Value: lexer.Token{
							Tag:   lexer.TokenTagWord,
							Value: "c",
							Loc:   lexer.Location{Col: 12},
						},
					},
					Args: []Expr{},
				},
			},
		},
		{
			name:    "fails to parse an invalid type(1)",
			source:  "type 1 1",
			wantErr: ErrUnexpectedToken,
		},
		{
			name:    "fails to parse an invalid type(2)",
			source:  "type",
			wantErr: ErrUnexpectedToken,
		},
		{
			name:    "fails to parse an invalid type(3)",
			source:  "123",
			wantErr: ErrWasExpectingTypeDecl,
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			p := NewFromString("", tt.source)
			actualDecl, actualErr := p.parseTypeDecl()
			if tt.wantErr != nil {
				assert.ErrorIs(t, actualErr, tt.wantErr)
			} else {
				assert.NoError(t, actualErr)
				assert.Equal(t, tt.wantDecl, actualDecl)
			}
		})
	}
}

func TestParser_parseProcDecl(t *testing.T) {
	cases := []struct {
		name     string
		source   string
		wantDecl Decl
		wantErr  error
	}{
		{
			name:   "parses proc with receiver, multiple args and meta",
			source: "proc (a) b(c, d) -> e meta f()",
			wantDecl: &ProcDecl{
				Receiver: &Binding{
					Name: lexer.Token{
						Tag:   lexer.TokenTagWord,
						Value: "a",
						Loc:   lexer.Location{Col: 6},
					},
				},
				Name: lexer.Token{
					Tag:   lexer.TokenTagWord,
					Value: "b",
					Loc:   lexer.Location{Col: 9},
				},
				Params: []Binding{
					{
						Name: lexer.Token{
							Tag:   lexer.TokenTagWord,
							Value: "c",
							Loc:   lexer.Location{Col: 11},
						},
					},
					{
						Name: lexer.Token{
							Tag:   lexer.TokenTagWord,
							Value: "d",
							Loc:   lexer.Location{Col: 14},
						},
					},
				},
				ReturnType: &IdentExpr{
					Value: lexer.Token{
						Tag:   lexer.TokenTagWord,
						Value: "e",
						Loc:   lexer.Location{Col: 20},
					},
				},
				Meta: &MetaCall{
					Base: &IdentExpr{
						Value: lexer.Token{
							Tag:   lexer.TokenTagWord,
							Value: "f",
							Loc:   lexer.Location{Col: 27},
						},
					},
					Args: []Expr{},
				},
			},
		},
		{
			name:   "parses proc with receiver, multiple args and without meta",
			source: "proc (a) b(c, d) -> e",
			wantDecl: &ProcDecl{
				Receiver: &Binding{
					Name: lexer.Token{
						Tag:   lexer.TokenTagWord,
						Value: "a",
						Loc:   lexer.Location{Col: 6},
					},
				},
				Name: lexer.Token{
					Tag:   lexer.TokenTagWord,
					Value: "b",
					Loc:   lexer.Location{Col: 9},
				},
				Params: []Binding{
					{
						Name: lexer.Token{
							Tag:   lexer.TokenTagWord,
							Value: "c",
							Loc:   lexer.Location{Col: 11},
						},
					},
					{
						Name: lexer.Token{
							Tag:   lexer.TokenTagWord,
							Value: "d",
							Loc:   lexer.Location{Col: 14},
						},
					},
				},
				ReturnType: &IdentExpr{
					Value: lexer.Token{
						Tag:   lexer.TokenTagWord,
						Value: "e",
						Loc:   lexer.Location{Col: 20},
					},
				},
			},
		},
		{
			name:   "parses proc with multiple args and without receiver and meta",
			source: "proc b(c, d) -> e",
			wantDecl: &ProcDecl{
				Name: lexer.Token{
					Tag:   lexer.TokenTagWord,
					Value: "b",
					Loc:   lexer.Location{Col: 5},
				},
				Params: []Binding{
					{
						Name: lexer.Token{
							Tag:   lexer.TokenTagWord,
							Value: "c",
							Loc:   lexer.Location{Col: 7},
						},
					},
					{
						Name: lexer.Token{
							Tag:   lexer.TokenTagWord,
							Value: "d",
							Loc:   lexer.Location{Col: 10},
						},
					},
				},
				ReturnType: &IdentExpr{
					Value: lexer.Token{
						Tag:   lexer.TokenTagWord,
						Value: "e",
						Loc:   lexer.Location{Col: 16},
					},
				},
			},
		},
		{
			name:   "parses proc with single arg and without receiver and meta",
			source: "proc b(c) -> e",
			wantDecl: &ProcDecl{
				Name: lexer.Token{
					Tag:   lexer.TokenTagWord,
					Value: "b",
					Loc:   lexer.Location{Col: 5},
				},
				Params: []Binding{
					{
						Name: lexer.Token{
							Tag:   lexer.TokenTagWord,
							Value: "c",
							Loc:   lexer.Location{Col: 7},
						},
					},
				},
				ReturnType: &IdentExpr{
					Value: lexer.Token{
						Tag:   lexer.TokenTagWord,
						Value: "e",
						Loc:   lexer.Location{Col: 13},
					},
				},
			},
		},
		{
			name:   "parses proc without args, receiver and meta",
			source: "proc b() -> e",
			wantDecl: &ProcDecl{
				Name: lexer.Token{
					Tag:   lexer.TokenTagWord,
					Value: "b",
					Loc:   lexer.Location{Col: 5},
				},
				Params: []Binding{},
				ReturnType: &IdentExpr{
					Value: lexer.Token{
						Tag:   lexer.TokenTagWord,
						Value: "e",
						Loc:   lexer.Location{Col: 12},
					},
				},
			},
		},
		{
			name:    "fails to parse invalid proc (1)",
			source:  "proc (a) b(c, d) -> e meta",
			wantErr: ErrWasExpectingAtom,
		},
		{
			name:    "fails to parse invalid proc (2)",
			source:  "proc (a) b(c, d) ->",
			wantErr: ErrWasExpectingAtom,
		},
		{
			name:    "fails to parse invalid proc (3)",
			source:  "proc (a) b(c, d)",
			wantErr: ErrUnexpectedToken,
		},
		{
			name:    "fails to parse invalid proc (4)",
			source:  "proc (a) b(c,",
			wantErr: ErrUnexpectedToken,
		},
		{
			name:    "fails to parse invalid proc (5)",
			source:  "proc (a) b(",
			wantErr: ErrUnexpectedToken,
		},
		{
			name:    "fails to parse invalid proc (6)",
			source:  "proc (a)",
			wantErr: ErrUnexpectedToken,
		},
		{
			name:    "fails to parse invalid proc (7)",
			source:  "proc b(",
			wantErr: ErrUnexpectedToken,
		},
		{
			name:    "fails to parse invalid proc (8)",
			source:  "proc",
			wantErr: ErrUnexpectedToken,
		},
		{
			name:    "fails to parse invalid proc (9)",
			source:  "123",
			wantErr: ErrWasExpectingProcDecl,
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			p := NewFromString("", tt.source)
			actualDecl, actualErr := p.parseProcDecl()
			if tt.wantErr != nil {
				assert.ErrorIs(t, actualErr, tt.wantErr)
			} else {
				assert.NoError(t, actualErr)
				assert.Equal(t, tt.wantDecl, actualDecl)
			}
		})
	}
}
