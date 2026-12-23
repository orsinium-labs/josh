package middlewares

import (
	"github.com/orsinium-labs/josh"
)

// With is a middleware that adds the given value into request context using [josh.WithSingleton].
func With[D any](data D, h josh.Handler) josh.Handler {
	return func(r josh.Req) (resp josh.Resp) {
		r = josh.Must(josh.WithSingleton(r, data))
		return h(r)
	}
}

// With2 is like [With] but sets 2 values in one go.
func With2[A, B any](a A, b B, h josh.Handler) josh.Handler {
	return func(r josh.Req) (resp josh.Resp) {
		r = josh.Must(josh.WithSingleton(r, a))
		r = josh.Must(josh.WithSingleton(r, b))
		return h(r)
	}
}

// With3 is like [With] but sets 3 values in one go.
func With3[A, B, C any](a A, b B, c C, h josh.Handler) josh.Handler {
	return func(r josh.Req) (resp josh.Resp) {
		r = josh.Must(josh.WithSingleton(r, a))
		r = josh.Must(josh.WithSingleton(r, b))
		r = josh.Must(josh.WithSingleton(r, c))
		return h(r)
	}
}

// With4 is like [With] but sets 4 values in one go.
func With4[A, B, C, D any](a A, b B, c C, d D, h josh.Handler) josh.Handler {
	return func(r josh.Req) (resp josh.Resp) {
		r = josh.Must(josh.WithSingleton(r, a))
		r = josh.Must(josh.WithSingleton(r, b))
		r = josh.Must(josh.WithSingleton(r, c))
		r = josh.Must(josh.WithSingleton(r, d))
		return h(r)
	}
}

// With5 is like [With] but sets 5 values in one go.
func With5[A, B, C, D, E any](a A, b B, c C, d D, e E, h josh.Handler) josh.Handler {
	return func(r josh.Req) (resp josh.Resp) {
		r = josh.Must(josh.WithSingleton(r, a))
		r = josh.Must(josh.WithSingleton(r, b))
		r = josh.Must(josh.WithSingleton(r, c))
		r = josh.Must(josh.WithSingleton(r, d))
		r = josh.Must(josh.WithSingleton(r, e))
		return h(r)
	}
}

// With6 is like [With] but sets 6 values in one go.
func With6[A, B, C, D, E, F any](
	a A, b B, c C, d D, e E, f F, h josh.Handler,
) josh.Handler {
	return func(r josh.Req) (resp josh.Resp) {
		r = josh.Must(josh.WithSingleton(r, a))
		r = josh.Must(josh.WithSingleton(r, b))
		r = josh.Must(josh.WithSingleton(r, c))
		r = josh.Must(josh.WithSingleton(r, d))
		r = josh.Must(josh.WithSingleton(r, e))
		r = josh.Must(josh.WithSingleton(r, f))
		return h(r)
	}
}

// With7 is like [With] but sets 7 values in one go.
func With7[A, B, C, D, E, F, G any](
	a A, b B, c C, d D, e E, f F, g G, h josh.Handler,
) josh.Handler {
	return func(r josh.Req) (resp josh.Resp) {
		r = josh.Must(josh.WithSingleton(r, a))
		r = josh.Must(josh.WithSingleton(r, b))
		r = josh.Must(josh.WithSingleton(r, c))
		r = josh.Must(josh.WithSingleton(r, d))
		r = josh.Must(josh.WithSingleton(r, e))
		r = josh.Must(josh.WithSingleton(r, f))
		r = josh.Must(josh.WithSingleton(r, g))
		return h(r)
	}
}

// With8 is like [With] but sets 8 values in one go.
func With8[A, B, C, D, E, F, G, I any](
	a A, b B, c C, d D, e E, f F, g G, i I, h josh.Handler,
) josh.Handler {
	return func(r josh.Req) (resp josh.Resp) {
		r = josh.Must(josh.WithSingleton(r, a))
		r = josh.Must(josh.WithSingleton(r, b))
		r = josh.Must(josh.WithSingleton(r, c))
		r = josh.Must(josh.WithSingleton(r, d))
		r = josh.Must(josh.WithSingleton(r, e))
		r = josh.Must(josh.WithSingleton(r, f))
		r = josh.Must(josh.WithSingleton(r, g))
		r = josh.Must(josh.WithSingleton(r, i))
		return h(r)
	}
}

// With9 is like [With] but sets 9 values in one go.
func With9[A, B, C, D, E, F, G, I, K any](
	a A, b B, c C, d D, e E, f F, g G, i I, k K, h josh.Handler,
) josh.Handler {
	return func(r josh.Req) (resp josh.Resp) {
		r = josh.Must(josh.WithSingleton(r, a))
		r = josh.Must(josh.WithSingleton(r, b))
		r = josh.Must(josh.WithSingleton(r, c))
		r = josh.Must(josh.WithSingleton(r, d))
		r = josh.Must(josh.WithSingleton(r, e))
		r = josh.Must(josh.WithSingleton(r, f))
		r = josh.Must(josh.WithSingleton(r, g))
		r = josh.Must(josh.WithSingleton(r, i))
		r = josh.Must(josh.WithSingleton(r, k))
		return h(r)
	}
}

// With10 is like [With] but sets 10 values in one go.
func With10[A, B, C, D, E, F, G, I, K, L any](
	a A, b B, c C, d D, e E, f F, g G, i I, k K, l L, h josh.Handler,
) josh.Handler {
	return func(r josh.Req) (resp josh.Resp) {
		r = josh.Must(josh.WithSingleton(r, a))
		r = josh.Must(josh.WithSingleton(r, b))
		r = josh.Must(josh.WithSingleton(r, c))
		r = josh.Must(josh.WithSingleton(r, d))
		r = josh.Must(josh.WithSingleton(r, e))
		r = josh.Must(josh.WithSingleton(r, f))
		r = josh.Must(josh.WithSingleton(r, g))
		r = josh.Must(josh.WithSingleton(r, i))
		r = josh.Must(josh.WithSingleton(r, k))
		r = josh.Must(josh.WithSingleton(r, l))
		return h(r)
	}
}

// With11 is like [With] but sets 11 values in one go.
func With11[A, B, C, D, E, F, G, I, K, L, M any](
	a A, b B, c C, d D, e E, f F, g G, i I, k K, l L, m M, h josh.Handler,
) josh.Handler {
	return func(r josh.Req) (resp josh.Resp) {
		r = josh.Must(josh.WithSingleton(r, a))
		r = josh.Must(josh.WithSingleton(r, b))
		r = josh.Must(josh.WithSingleton(r, c))
		r = josh.Must(josh.WithSingleton(r, d))
		r = josh.Must(josh.WithSingleton(r, e))
		r = josh.Must(josh.WithSingleton(r, f))
		r = josh.Must(josh.WithSingleton(r, g))
		r = josh.Must(josh.WithSingleton(r, i))
		r = josh.Must(josh.WithSingleton(r, k))
		r = josh.Must(josh.WithSingleton(r, l))
		r = josh.Must(josh.WithSingleton(r, m))
		return h(r)
	}
}

// With12 is like [With] but sets 12 values in one go.
func With12[A, B, C, D, E, F, G, I, K, L, M, N any](
	a A, b B, c C, d D, e E, f F, g G, i I, k K, l L, m M, n N, h josh.Handler,
) josh.Handler {
	return func(r josh.Req) (resp josh.Resp) {
		r = josh.Must(josh.WithSingleton(r, a))
		r = josh.Must(josh.WithSingleton(r, b))
		r = josh.Must(josh.WithSingleton(r, c))
		r = josh.Must(josh.WithSingleton(r, d))
		r = josh.Must(josh.WithSingleton(r, e))
		r = josh.Must(josh.WithSingleton(r, f))
		r = josh.Must(josh.WithSingleton(r, g))
		r = josh.Must(josh.WithSingleton(r, i))
		r = josh.Must(josh.WithSingleton(r, k))
		r = josh.Must(josh.WithSingleton(r, l))
		r = josh.Must(josh.WithSingleton(r, m))
		r = josh.Must(josh.WithSingleton(r, n))
		return h(r)
	}
}

// With13 is like [With] but sets 13 values in one go.
func With13[A, B, C, D, E, F, G, I, K, L, M, N, O any](
	a A, b B, c C, d D, e E, f F, g G, i I, k K, l L, m M, n N, o O, h josh.Handler,
) josh.Handler {
	return func(r josh.Req) (resp josh.Resp) {
		r = josh.Must(josh.WithSingleton(r, a))
		r = josh.Must(josh.WithSingleton(r, b))
		r = josh.Must(josh.WithSingleton(r, c))
		r = josh.Must(josh.WithSingleton(r, d))
		r = josh.Must(josh.WithSingleton(r, e))
		r = josh.Must(josh.WithSingleton(r, f))
		r = josh.Must(josh.WithSingleton(r, g))
		r = josh.Must(josh.WithSingleton(r, i))
		r = josh.Must(josh.WithSingleton(r, k))
		r = josh.Must(josh.WithSingleton(r, l))
		r = josh.Must(josh.WithSingleton(r, m))
		r = josh.Must(josh.WithSingleton(r, n))
		r = josh.Must(josh.WithSingleton(r, o))
		return h(r)
	}
}

// With14 is like [With] but sets 14 values in one go.
func With14[A, B, C, D, E, F, G, I, K, L, M, N, O, P any](
	a A, b B, c C, d D, e E, f F, g G, i I, k K, l L, m M, n N, o O, p P, h josh.Handler,
) josh.Handler {
	return func(r josh.Req) (resp josh.Resp) {
		r = josh.Must(josh.WithSingleton(r, a))
		r = josh.Must(josh.WithSingleton(r, b))
		r = josh.Must(josh.WithSingleton(r, c))
		r = josh.Must(josh.WithSingleton(r, d))
		r = josh.Must(josh.WithSingleton(r, e))
		r = josh.Must(josh.WithSingleton(r, f))
		r = josh.Must(josh.WithSingleton(r, g))
		r = josh.Must(josh.WithSingleton(r, i))
		r = josh.Must(josh.WithSingleton(r, k))
		r = josh.Must(josh.WithSingleton(r, l))
		r = josh.Must(josh.WithSingleton(r, m))
		r = josh.Must(josh.WithSingleton(r, n))
		r = josh.Must(josh.WithSingleton(r, o))
		r = josh.Must(josh.WithSingleton(r, p))
		return h(r)
	}
}

// With15 is like [With] but sets 15 values in one go.
func With15[A, B, C, D, E, F, G, I, K, L, M, N, O, P, Q any](
	a A, b B, c C, d D, e E, f F, g G, i I, k K, l L, m M, n N, o O, p P, q Q, h josh.Handler,
) josh.Handler {
	return func(r josh.Req) (resp josh.Resp) {
		r = josh.Must(josh.WithSingleton(r, a))
		r = josh.Must(josh.WithSingleton(r, b))
		r = josh.Must(josh.WithSingleton(r, c))
		r = josh.Must(josh.WithSingleton(r, d))
		r = josh.Must(josh.WithSingleton(r, e))
		r = josh.Must(josh.WithSingleton(r, f))
		r = josh.Must(josh.WithSingleton(r, g))
		r = josh.Must(josh.WithSingleton(r, i))
		r = josh.Must(josh.WithSingleton(r, k))
		r = josh.Must(josh.WithSingleton(r, l))
		r = josh.Must(josh.WithSingleton(r, m))
		r = josh.Must(josh.WithSingleton(r, n))
		r = josh.Must(josh.WithSingleton(r, o))
		r = josh.Must(josh.WithSingleton(r, p))
		r = josh.Must(josh.WithSingleton(r, q))
		return h(r)
	}
}
