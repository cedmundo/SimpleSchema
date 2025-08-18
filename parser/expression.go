package parser

import (
	"errors"
	"fmt"

	"github.com/cedmundo/SimpleSchema/lexer"
)

type Expr interface {
	expr()
}

// LiteralExpr any literal value
type LiteralExpr struct {
	Value lexer.Token
}

// IdentExpr is an identifier
type IdentExpr struct {
	Value lexer.Token
}

// Field an individual binding with optional metadata
type Field struct {
	Metadata Expr
	Binding  Binding
}

// RecordExpr is a type product
type RecordExpr struct {
	Fields []Field
}

// VariantExpr is a type coproduct
type VariantExpr struct {
	Fields []Field
}

// LookupExpr is a lookup operation to search name within a namespace
type LookupExpr struct {
	Namespace Expr
	Lookup    Expr
}

// IndexExpr is a index operation
type IndexExpr struct {
	Base  Expr
	Index Expr
}

// CallExpr is a call operation
type CallExpr struct {
	Base Expr
	Args []Expr
}

// RefExpr is an unary operation over a type or value
type RefExpr struct {
	Operand Expr
}

// DirInExpr is an unary operation indicating argument input directionality
type DirInExpr struct {
	Operand Expr
}

// DirOutExpr is an unary operation indicating argument output directionality
type DirOutExpr struct {
	Operand Expr
}

// UnaryExternExpr is an unary operation indicating argument unknown directionality
type DirExtExpr struct {
	Operand Expr
}

var (
	// ErrWasExpectingLiteral returned when stream does not contain a literal
	ErrWasExpectingLiteral = errors.New("was expecting a literal")

	// ErrWasExpectingIdent returned when stream does not contain an id
	ErrWasExpectingIdent = errors.New("was expecting a identifier")

	// ErrWasExpectingGroup returned when stream does not contain the punct '('
	ErrWasExpectingGroup = errors.New("was expecting a group")

	// ErrWasExpectingRecord returned when stream does not contain the punct '('
	ErrWasExpectingRecord = errors.New("was expecting a record")

	// ErrWasExpectingVariant returned when stream does not contain the punct '('
	ErrWasExpectingVariant = errors.New("was expecting a variant")

	// ErrWasExpectingAtom returned when stream does not contain a valid atom
	ErrWasExpectingAtom = errors.New("was expecting an atom: group, id or literal")

	// ErrUnclosedGroup returned when a group does not have a matching ')'
	ErrUnclosedGroup = errors.New("group is unclosed")

	// ErrUnclosedBlock returned when a group does not have a matching '}'
	ErrUnclosedBlock = errors.New("block is unclosed")

	// ErrUnclosedIndex returned when a group does not have a matching ']'
	ErrUnclosedIndex = errors.New("index is unclosed")

	// ErrUnclosedCall returned when a group does not have a matching ')' as call
	ErrUnclosedCall = errors.New("call is unclosed")

	// ErrWasExpectingIndex returned when stream does not contain a subscript index
	ErrWasExpectingIndex = errors.New("was expecting index")

	// ErrWasExpectingCall returned when stream does not contain a subscript call
	ErrWasExpectingCall = errors.New("was expecting call")

	// ErrWasExpectingLookup returned when stream does not contain a subscript lookup
	ErrWasExpectingLookup = errors.New("was expecting lookup")
)

func (LiteralExpr) expr() {}

func (IdentExpr) expr() {}

func (RecordExpr) expr() {}

func (VariantExpr) expr() {}

func (LookupExpr) expr() {}

func (IndexExpr) expr() {}

func (CallExpr) expr() {}

func (RefExpr) expr() {}

func (DirInExpr) expr() {}

func (DirOutExpr) expr() {}

func (DirExtExpr) expr() {}

func (p *Parser) parseLiteralExpr() (Expr, error) {
	token, err := p.expect(
		lexer.Token{Tag: lexer.TokenTagBinInt},
		lexer.Token{Tag: lexer.TokenTagDecInt},
		lexer.Token{Tag: lexer.TokenTagOctInt},
		lexer.Token{Tag: lexer.TokenTagHexInt},
		lexer.Token{Tag: lexer.TokenTagFloat},
		lexer.Token{Tag: lexer.TokenTagString},
	)
	if err != nil && errors.Is(err, ErrUnexpectedToken) {
		return nil, ErrWasExpectingLiteral
	} else if err != nil {
		return nil, err
	}

	return &LiteralExpr{Value: token}, nil
}

func (p *Parser) parseIdentExpr() (Expr, error) {
	token, err := p.expect(lexer.Token{Tag: lexer.TokenTagWord})
	if err != nil && errors.Is(err, ErrUnexpectedToken) {
		return nil, ErrWasExpectingIdent
	} else if err != nil {
		return nil, err
	}

	return &IdentExpr{Value: token}, nil
}

func (p *Parser) parseGroupExpr() (Expr, error) {
	_, err := p.expect(openingPar)
	if err != nil && errors.Is(err, ErrUnexpectedToken) {
		return nil, ErrWasExpectingGroup
	} else if err != nil {
		return nil, err
	}

	group, err := p.parseExpr()
	if err != nil {
		return nil, err
	}

	_, err = p.expect(closingPar)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrUnclosedGroup, err)
	}

	return group, nil
}

func (p *Parser) parseRecordExpr() (Expr, error) {
	_, err := p.expect(keywordRecord)
	if err != nil && errors.Is(err, ErrUnexpectedToken) {
		return nil, ErrWasExpectingRecord
	} else if err != nil {
		return nil, err
	}

	fields, err := p.parseFields()
	if err != nil {
		return nil, err
	}

	return &RecordExpr{fields}, nil
}

func (p *Parser) parseVariantExpr() (Expr, error) {
	_, err := p.expect(keywordVariant)
	if err != nil && errors.Is(err, ErrUnexpectedToken) {
		return nil, ErrWasExpectingVariant
	} else if err != nil {
		return nil, err
	}

	fields, err := p.parseFields()
	if err != nil {
		return nil, err
	}

	return &VariantExpr{fields}, nil
}

func (p *Parser) parseFields() ([]Field, error) {
	_, err := p.expect(openingCBR)
	if err != nil {
		return nil, err
	}

	// end of lines right after '{'
	_, err = p.expect(eolToken)
	if err != nil && !errors.Is(err, ErrUnexpectedToken) {
		return nil, err
	}

	fields := make([]Field, 0)
	for {
		field := Field{}
		err = p.checkAhead(closingCBR)
		if err == nil {
			break
		}

		_, err = p.expect(keywordMeta)
		if err == nil {
			field.Metadata, err = p.parseExpr()
			if err != nil {
				return fields, err
			}

			_, err = p.expect(eolToken)
			if err != nil {
				return fields, err
			}
		}

		field.Binding, err = p.parseBinding()
		if err != nil {
			return fields, err
		}

		_, err = p.expect(eolToken)
		if err != nil {
			return fields, err
		}

		fields = append(fields, field)
	}

	_, err = p.expect(closingCBR)
	if err != nil {
		return nil, ErrUnclosedBlock
	}

	return fields, nil
}

func (p *Parser) parseAtomExpr() (Expr, error) {
	group, err := p.parseGroupExpr()
	if err != nil && !errors.Is(err, ErrWasExpectingGroup) {
		return nil, err
	} else if err == nil {
		return group, nil
	}

	record, err := p.parseRecordExpr()
	if err != nil && !errors.Is(err, ErrWasExpectingRecord) {
		return nil, err
	} else if err == nil {
		return record, nil
	}

	variant, err := p.parseVariantExpr()
	if err != nil && !errors.Is(err, ErrWasExpectingVariant) {
		return nil, err
	} else if err == nil {
		return variant, nil
	}

	literal, err := p.parseLiteralExpr()
	if err != nil && !errors.Is(err, ErrWasExpectingLiteral) {
		return nil, err
	} else if err == nil {
		return literal, nil
	}

	ident, err := p.parseIdentExpr()
	if err != nil && !errors.Is(err, ErrWasExpectingIdent) {
		return nil, err
	} else if err == nil {
		return ident, nil
	}

	return nil, ErrWasExpectingAtom
}

func (p *Parser) parseSuffixIndex() (Expr, error) {
	_, err := p.expect(openingSBR)
	if err != nil && errors.Is(err, ErrUnexpectedToken) {
		return nil, ErrWasExpectingIndex
	} else if err != nil {
		return nil, err
	}

	_, err = p.expect(closingSBR)
	if err == nil {
		// empty index[]
		return nil, nil
	}

	expr, err := p.parseExpr()
	if err != nil {
		return nil, err
	}

	_, err = p.expect(closingSBR)
	if err != nil {
		return nil, ErrUnclosedIndex
	}

	return expr, nil
}

func (p *Parser) parseSuffixCall() ([]Expr, error) {
	_, err := p.expect(openingPar)
	if err != nil && errors.Is(err, ErrUnexpectedToken) {
		return nil, ErrWasExpectingCall
	} else if err != nil {
		return nil, err
	}

	args := make([]Expr, 0)
	for {
		err = p.checkAhead(closingPar)
		if err == nil {
			break
		}

		expr, err := p.parseExpr()
		if err != nil {
			return nil, err
		}

		args = append(args, expr)
		_, err = p.expect(commaPunct)
		if err == nil {
			continue
		}

		break
	}

	_, err = p.expect(closingPar)
	if err != nil {
		return nil, ErrUnclosedCall
	}

	return args, nil
}

func (p *Parser) parseSuffixLookup() (Expr, error) {
	_, err := p.expect(dotPunct)
	if err != nil && errors.Is(err, ErrUnexpectedToken) {
		return nil, ErrWasExpectingLookup
	} else if err != nil {
		return nil, err
	}

	return p.parseAtomExpr()
}

func (p *Parser) parseSubscriptExpr() (Expr, error) {
	var base Expr
	var err error

	base, err = p.parseAtomExpr()
	if err != nil {
		return nil, err
	}

	for {
		index, err := p.parseSuffixIndex()
		if err != nil && !errors.Is(err, ErrWasExpectingIndex) {
			return nil, err
		} else if err == nil {
			base = &IndexExpr{Base: base, Index: index}
			continue
		}

		args, err := p.parseSuffixCall()
		if err != nil && !errors.Is(err, ErrWasExpectingCall) {
			return nil, err
		} else if err == nil {
			base = &CallExpr{Base: base, Args: args}
			continue
		}

		lookup, err := p.parseSuffixLookup()
		if err != nil && !errors.Is(err, ErrWasExpectingLookup) {
			return nil, err
		} else if err == nil {
			base = &LookupExpr{
				Namespace: base,
				Lookup:    lookup,
			}
			continue
		}

		break
	}

	return base, nil
}

func (p *Parser) parseUnaryRef() (Expr, error) {
	_, err := p.expect(asteriskPunct)
	if err == nil {
		expr, err := p.parseSubscriptExpr()
		if err != nil {
			return nil, err
		}

		return &RefExpr{Operand: expr}, nil
	}

	return p.parseSubscriptExpr()
}

func (p *Parser) parseUnaryDir() (Expr, error) {
	_, err := p.expect(keywordIn)
	if err == nil {
		expr, err := p.parseUnaryRef()
		if err != nil {
			return nil, err
		}

		return &DirInExpr{Operand: expr}, nil
	}

	_, err = p.expect(keywordOut)
	if err == nil {
		expr, err := p.parseUnaryRef()
		if err != nil {
			return nil, err
		}

		return &DirOutExpr{Operand: expr}, nil
	}

	_, err = p.expect(keywordExtern)
	if err == nil {
		expr, err := p.parseUnaryRef()
		if err != nil {
			return nil, err
		}

		return &DirExtExpr{Operand: expr}, nil
	}

	return p.parseUnaryRef()
}

func (p *Parser) parseExpr() (Expr, error) {
	return p.parseUnaryDir()
}
