package payroll

import (
	"errors"
	"fmt"

	"github.com/traefik/yaegi/interp"
	"github.com/traefik/yaegi/stdlib"
	"github.com/traefik/yaegi/stdlib/unrestricted"
)

func Calculate(grossCents int64) (int64, error) {
	i := interp.New(interp.Options{Unrestricted: true})
	if err := i.Use(stdlib.Symbols); err != nil {
		return 0, fmt.Errorf("load standard library: %w", err)
	}
	if err := i.Use(unrestricted.Symbols); err != nil {
		return 0, fmt.Errorf("load payroll runtime: %w", err)
	}
	if _, err := i.EvalPath("rules/current.go"); err != nil {
		return 0, fmt.Errorf("load payroll rule: %w", err)
	}
	v, err := i.Eval("rules.Deductions")
	if err != nil {
		return 0, fmt.Errorf("find deductions rule: %w", err)
	}
	calculate, ok := v.Interface().(func(int64) int64)
	if !ok {
		return 0, errors.New("deductions rule has wrong signature")
	}
	return calculate(grossCents), nil
}
