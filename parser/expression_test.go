package parser

import (
	"testing"

	"github.com/cedmundo/SimpleSchema/lexer"
	"github.com/stretchr/testify/assert"
)

func TestParser_parseAtomExpr(t *testing.T) {
	cases := []struct {
		name     string
		source   string
		wantExpr Expr
		wantErr  error
	}{
		{
			name:   "successfully parses any literal",
			source: "1234",
			wantExpr: &LiteralExpr{
				Value: lexer.Token{
					Tag:   lexer.TokenTagDecInt,
					Value: "1234",
					Loc:   lexer.Location{Row: 0, Col: 0},
				},
			},
		},
		{
			name:   "successfully parses any identifier",
			source: "id",
			wantExpr: &IdentExpr{
				Value: lexer.Token{
					Tag:   lexer.TokenTagWord,
					Value: "id",
					Loc:   lexer.Location{Row: 0, Col: 0},
				},
			},
		},
		{
			name:   "successfully parses any group",
			source: "(12)",
			wantExpr: &LiteralExpr{
				Value: lexer.Token{
					Tag:   lexer.TokenTagDecInt,
					Value: "12",
					Loc:   lexer.Location{Row: 0, Col: 1},
				},
			},
		},
		{
			name:   "successfully parses empty record",
			source: "record{}",
			wantExpr: &RecordExpr{
				Fields: make([]Binding, 0),
			},
		},
		{
			name:   "successfully parses empty variant",
			source: "variant{}",
			wantExpr: &VariantExpr{
				Fields: make([]Binding, 0),
			},
		},
		{
			name:   "successfully parses record with a single name-only field",
			source: "record{ example; }",
			wantExpr: &RecordExpr{Fields: []Binding{
				{
					Name: lexer.Token{
						Tag:   lexer.TokenTagWord,
						Value: "example",
						Loc:   lexer.Location{Col: 8},
					},
				},
			}},
		},
		{
			name:   "successfully parses record with a multiple fields",
			source: "record{ example1; example2; }",
			wantExpr: &RecordExpr{Fields: []Binding{
				{
					Name: lexer.Token{
						Tag:   lexer.TokenTagWord,
						Value: "example1",
						Loc:   lexer.Location{Col: 8},
					},
				},
				{
					Name: lexer.Token{
						Tag:   lexer.TokenTagWord,
						Value: "example2",
						Loc:   lexer.Location{Col: 18},
					},
				},
			}},
		},
		{
			name:    "fails to parse a group, identifier or literal",
			source:  "+",
			wantErr: ErrWasExpectingAtom,
		},
		{
			name:    "fails to parse a group because it is unclosed",
			source:  "(not_closed",
			wantErr: ErrUnclosedGroup,
		},
		{
			name:    "fails to parse a literal because it is invalid",
			source:  "\"not closed string",
			wantErr: lexer.ErrUnterminatedStringLiteral,
		},
		{
			name:    "fails to parse a record with unclosed block",
			source:  "record{",
			wantErr: ErrUnexpectedToken,
		},
		{
			name:    "fails to parse a variant with unclosed block",
			source:  "variant{",
			wantErr: ErrUnexpectedToken,
		},
		{
			name:    "fails to parse a record with invalid binding 1",
			source:  "record{ a: ",
			wantErr: ErrWasExpectingAtom,
		},
		{
			name:    "fails to parse a record with invalid binding 2",
			source:  "record{ a: b = ",
			wantErr: ErrWasExpectingAtom,
		},
		{
			name:    "fails to parse a record with invalid binding 3",
			source:  "record{ a: b = c }",
			wantErr: ErrUnexpectedToken,
		},
		{
			name:    "fails to parse a record with invalid binding 4",
			source:  "record{ meta invalid a: b = c }",
			wantErr: ErrUnexpectedToken,
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			p := NewFromString("", tt.source)
			actualExpr, actualErr := p.parseAtomExpr()
			if tt.wantErr != nil {
				assert.ErrorIs(t, actualErr, tt.wantErr)
			} else {
				assert.NoError(t, actualErr)
				assert.Equal(t, tt.wantExpr, actualExpr)
			}
		})
	}
}

func TestParser_parseSusbcriptExpr(t *testing.T) {
	cases := []struct {
		name     string
		source   string
		wantExpr Expr
		wantErr  error
	}{
		{
			name:   "sucessfully parses no subscript",
			source: "a",
			wantExpr: &IdentExpr{
				Value: lexer.Token{
					Tag:   lexer.TokenTagWord,
					Value: "a",
					Loc:   lexer.Location{Col: 0},
				},
			},
		},
		{
			name:   "sucessfully parses empty index subscript",
			source: "a[]",
			wantExpr: &IndexExpr{
				Base: &IdentExpr{
					Value: lexer.Token{
						Tag:   lexer.TokenTagWord,
						Value: "a",
						Loc:   lexer.Location{Col: 0},
					},
				},
			},
		},
		{
			name:   "sucessfully parses non-empty index subscript",
			source: "a[1]",
			wantExpr: &IndexExpr{
				Base: &IdentExpr{
					Value: lexer.Token{
						Tag:   lexer.TokenTagWord,
						Value: "a",
						Loc:   lexer.Location{Col: 0},
					},
				},
				Index: &LiteralExpr{
					Value: lexer.Token{
						Tag:   lexer.TokenTagDecInt,
						Value: "1",
						Loc:   lexer.Location{Col: 2},
					},
				},
			},
		},
		{
			name:   "sucessfully parses empty call subscript",
			source: "a()",
			wantExpr: &CallExpr{
				Base: &IdentExpr{
					Value: lexer.Token{
						Tag:   lexer.TokenTagWord,
						Value: "a",
						Loc:   lexer.Location{Col: 0},
					},
				},
				Args: []Expr{},
			},
		},
		{
			name:   "sucessfully parses single-arg call subscript",
			source: "a(1)",
			wantExpr: &CallExpr{
				Base: &IdentExpr{
					Value: lexer.Token{
						Tag:   lexer.TokenTagWord,
						Value: "a",
						Loc:   lexer.Location{Col: 0},
					},
				},
				Args: []Expr{&LiteralExpr{
					Value: lexer.Token{
						Tag:   lexer.TokenTagDecInt,
						Value: "1",
						Loc:   lexer.Location{Col: 2},
					},
				}},
			},
		},
		{
			name:   "sucessfully parses single-arg call subscript with trailing comma",
			source: "a(1,)",
			wantExpr: &CallExpr{
				Base: &IdentExpr{
					Value: lexer.Token{
						Tag:   lexer.TokenTagWord,
						Value: "a",
						Loc:   lexer.Location{Col: 0},
					},
				},
				Args: []Expr{&LiteralExpr{
					Value: lexer.Token{
						Tag:   lexer.TokenTagDecInt,
						Value: "1",
						Loc:   lexer.Location{Col: 2},
					},
				}},
			},
		},
		{
			name:   "sucessfully parses multiple-arg call subscript",
			source: "a(1, 2)",
			wantExpr: &CallExpr{
				Base: &IdentExpr{
					Value: lexer.Token{
						Tag:   lexer.TokenTagWord,
						Value: "a",
						Loc:   lexer.Location{Col: 0},
					},
				},
				Args: []Expr{
					&LiteralExpr{
						Value: lexer.Token{
							Tag:   lexer.TokenTagDecInt,
							Value: "1",
							Loc:   lexer.Location{Col: 2},
						},
					},
					&LiteralExpr{
						Value: lexer.Token{
							Tag:   lexer.TokenTagDecInt,
							Value: "2",
							Loc:   lexer.Location{Col: 5},
						},
					},
				},
			},
		},
		{
			name:   "sucessfully parses lookup subscript",
			source: "a.b",
			wantExpr: &LookupExpr{
				Namespace: &IdentExpr{
					Value: lexer.Token{
						Tag:   lexer.TokenTagWord,
						Value: "a",
						Loc:   lexer.Location{Col: 0},
					},
				},
				Lookup: &IdentExpr{
					Value: lexer.Token{
						Tag:   lexer.TokenTagWord,
						Value: "b",
						Loc:   lexer.Location{Col: 2},
					},
				},
			},
		},
		{
			name:   "sucessfully parses multiple subscripts",
			source: "a()[].b",
			wantExpr: &LookupExpr{
				Namespace: &IndexExpr{
					Base: &CallExpr{
						Base: &IdentExpr{
							Value: lexer.Token{
								Tag:   lexer.TokenTagWord,
								Value: "a",
								Loc:   lexer.Location{Col: 0},
							},
						},
						Args: []Expr{},
					},
				},
				Lookup: &IdentExpr{
					Value: lexer.Token{
						Tag:   lexer.TokenTagWord,
						Value: "b",
						Loc:   lexer.Location{Col: 6},
					},
				},
			},
		},
		{
			name:    "fails to parse an unclosing index subscript",
			source:  "a[1",
			wantErr: ErrUnclosedIndex,
		},
		{
			name:    "fails to parse an unclosing call subscript",
			source:  "a(1",
			wantErr: ErrUnclosedCall,
		},
		{
			name:    "fails to parse an invalid lookup subscript",
			source:  "a.+",
			wantErr: ErrWasExpectingAtom,
		},
		{
			name:    "fails to parse an invalid call subscript",
			source:  "a(1 2 3)",
			wantErr: ErrUnclosedCall,
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			p := NewFromString("", tt.source)
			actualExpr, actualErr := p.parseSubscriptExpr()
			if tt.wantErr != nil {
				assert.ErrorIs(t, actualErr, tt.wantErr)
			} else {
				assert.NoError(t, actualErr)
				assert.Equal(t, tt.wantExpr, actualExpr)
			}
		})
	}
}

func TestParser_parseUnaryRef(t *testing.T) {
	cases := []struct {
		name     string
		source   string
		wantExpr Expr
		wantErr  error
	}{
		{
			name:   "sucessfully parses no-ref operation",
			source: "a",
			wantExpr: &IdentExpr{
				Value: lexer.Token{
					Tag:   lexer.TokenTagWord,
					Value: "a",
					Loc:   lexer.Location{Col: 0},
				},
			},
		},
		{
			name:   "sucessfully parses ref operation",
			source: "*a",
			wantExpr: &RefExpr{
				Operand: &IdentExpr{
					Value: lexer.Token{
						Tag:   lexer.TokenTagWord,
						Value: "a",
						Loc:   lexer.Location{Col: 1},
					},
				},
			},
		},
		{
			name:    "fails to parse invalid operation",
			source:  "**",
			wantErr: ErrWasExpectingAtom,
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			p := NewFromString("", tt.source)
			actualExpr, actualErr := p.parseUnaryRef()
			if tt.wantErr != nil {
				assert.ErrorIs(t, actualErr, tt.wantErr)
			} else {
				assert.NoError(t, actualErr)
				assert.Equal(t, tt.wantExpr, actualExpr)
			}
		})
	}
}

func TestParser_parseUnaryDir(t *testing.T) {
	cases := []struct {
		name     string
		source   string
		wantExpr Expr
		wantErr  error
	}{
		{
			name:   "sucessfully parses no-dir operation",
			source: "a",
			wantExpr: &IdentExpr{
				Value: lexer.Token{
					Tag:   lexer.TokenTagWord,
					Value: "a",
					Loc:   lexer.Location{Col: 0},
				},
			},
		},
		{
			name:   "sucessfully parses dir operation",
			source: "in a",
			wantExpr: &DirInExpr{
				Operand: &IdentExpr{
					Value: lexer.Token{
						Tag:   lexer.TokenTagWord,
						Value: "a",
						Loc:   lexer.Location{Col: 3},
					},
				},
			},
		},
		{
			name:   "sucessfully parses dir operation with pointer",
			source: "out *a",
			wantExpr: &DirOutExpr{
				Operand: &RefExpr{
					Operand: &IdentExpr{
						Value: lexer.Token{
							Tag:   lexer.TokenTagWord,
							Value: "a",
							Loc:   lexer.Location{Col: 5},
						},
					},
				},
			},
		},
		{
			name:    "fails to parse invalid dir operation",
			source:  "in +",
			wantErr: ErrWasExpectingAtom,
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			p := NewFromString("", tt.source)
			actualExpr, actualErr := p.parseUnaryDir()
			if tt.wantErr != nil {
				assert.ErrorIs(t, actualErr, tt.wantErr)
			} else {
				assert.NoError(t, actualErr)
				assert.Equal(t, tt.wantExpr, actualExpr)
			}
		})
	}
}
