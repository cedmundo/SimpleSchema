package parser

import (
	"errors"
	"fmt"

	"github.com/cedmundo/SimpleSchema/lexer"
)

// Binding represents a assignation construct, with optional type and value
type Binding struct {
	Name  lexer.Token
	Type  Expr
	Value Expr
	Meta  Meta
}

var (
	// ErrWasExpectingBinding returned when stream does not start with identifier for name
	ErrWasExpectingBinding = errors.New("was expecing a binding")

	// ErrInvalidBinding returned when stream does not contain a valid binding construct
	ErrInvalidBinding = errors.New("invalid binding")
)

func (p *Parser) parseBinding() (Binding, error) {
	var binding Binding
	var err error

	binding.Name, err = p.expect(lexer.Token{Tag: lexer.TokenTagWord})
	if err != nil && errors.Is(err, ErrUnexpectedToken) {
		return binding, fmt.Errorf("%w, %w", err, ErrWasExpectingBinding)
	} else if err != nil {
		return binding, err
	}

	_, err = p.expect(colonPunct)
	if err == nil {
		binding.Type, err = p.parseExpr()
		if err != nil {
			return binding, fmt.Errorf("%w: %w", ErrInvalidBinding, err)
		}
	}

	_, err = p.expect(singleEqualPunct)
	if err == nil {
		binding.Value, err = p.parseExpr()
		if err != nil {
			return binding, fmt.Errorf("%w: %w", ErrInvalidBinding, err)
		}
	}

	err = p.checkAhead(keywordMeta)
	if err == nil {
		binding.Meta, err = p.parseMeta()
		if err != nil {
			return binding, fmt.Errorf("%w: %w", ErrInvalidBinding, err)
		}
	}

	return binding, nil
}
