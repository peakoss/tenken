// Package billing is nested under actions, which is one flat package.
package billing

import "context"

func ChargeCustomer(ctx context.Context) error {
	return nil
}

// Refund is checked like every action, wherever its package is.
func Refund(amount int) {}
