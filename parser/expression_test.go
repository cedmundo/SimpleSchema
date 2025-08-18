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
				Fields: make([]Field, 0),
			},
		},
		{
			name:   "successfully parses empty variant",
			source: "variant{}",
			wantExpr: &VariantExpr{
				Fields: make([]Field, 0),
			},
		},
		{
			name:   "successfully parses record with a single name-only field",
			source: "record{ example; }",
			wantExpr: &RecordExpr{
				Fields: []Field{{
					Binding: Binding{Name: lexer.Token{
						Tag:   lexer.TokenTagWord,
						Value: "example",
						Loc:   lexer.Location{Col: 8},
					}},
				}},
			},
		},
		{
			name:   "successfully parses record with a single name-type field",
			source: "record{ example: sint32; }",
			wantExpr: &RecordExpr{
				Fields: []Field{{
					Binding: Binding{
						Name: lexer.Token{
							Tag:   lexer.TokenTagWord,
							Value: "example",
							Loc:   lexer.Location{Col: 8},
						},
						Type: &IdentExpr{
							Value: lexer.Token{
								Tag:   lexer.TokenTagWord,
								Value: "sint32",
								Loc:   lexer.Location{Col: 17},
							},
						},
					},
				}},
			},
		},
		{
			name:   "successfully parses record with a single name-type-value field",
			source: "record{ example: sint32 = 10; }",
			wantExpr: &RecordExpr{
				Fields: []Field{{
					Binding: Binding{
						Name: lexer.Token{
							Tag:   lexer.TokenTagWord,
							Value: "example",
							Loc:   lexer.Location{Col: 8},
						},
						Type: &IdentExpr{
							Value: lexer.Token{
								Tag:   lexer.TokenTagWord,
								Value: "sint32",
								Loc:   lexer.Location{Col: 17},
							},
						},
						Value: &LiteralExpr{
							Value: lexer.Token{
								Tag:   lexer.TokenTagDecInt,
								Value: "10",
								Loc:   lexer.Location{Col: 26},
							},
						},
					},
				}},
			},
		},
		{
			name:   "successfully parses record with a multiple fields",
			source: "record{ example1; example2; }",
			wantExpr: &RecordExpr{
				Fields: []Field{
					{
						Binding: Binding{Name: lexer.Token{
							Tag:   lexer.TokenTagWord,
							Value: "example1",
							Loc:   lexer.Location{Col: 8},
						}},
					},
					{
						Binding: Binding{Name: lexer.Token{
							Tag:   lexer.TokenTagWord,
							Value: "example2",
							Loc:   lexer.Location{Col: 18},
						}},
					},
				},
			},
		},
		{
			name:   "successfully parses record with a field with metadata",
			source: "record{ meta x; example; }",
			wantExpr: &RecordExpr{
				Fields: []Field{{
					Metadata: &IdentExpr{
						Value: lexer.Token{
							Tag:   lexer.TokenTagWord,
							Value: "x",
							Loc:   lexer.Location{Col: 13},
						},
					},
					Binding: Binding{Name: lexer.Token{
						Tag:   lexer.TokenTagWord,
						Value: "example",
						Loc:   lexer.Location{Col: 16},
					}},
				}},
			},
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
