//go:build !windows

package main

import "context"

func followHostedParent(ctx context.Context) context.Context { return ctx }
