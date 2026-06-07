package main

import "testing"

func TestGcd(t *testing.T) {
	cases := []struct{ a, b, want int64 } {
		{12, 8, 4},
		{7, 13, 1},
		{0, 5, 5},
	}

	for _, c := range cases {
		got := gcd(c.a, c.b)
		if got != c.want {
			t.Errorf("gcd(%d, %d) = %d, want %d", c.a, c.b, got, c.want)
		}
	}
}

func TestDecompose(t *testing.T) {
	s, d := decompose(12)
	if s != 2 || d != 3 {
		t.Errorf("decompose(12) = (%d, %d), want (2, 3)", s, d)
	}
	s, d = decompose(6)
    if s != 1 || d != 3 {
        t.Errorf("decompose(6) = (%d, %d), want (1, 3)", s, d)
    }
}

func TestModExp(t *testing.T) {
	got := modExp(2, 10, 1000)
	if got != 24 {
		t.Errorf("modExp(2, 10, 1000) = %d, want 24", got)
	}
}


func TestRoundtrip(t *testing.T) {
    kp := genKeyPair()
    for m := int64(2); m < 100; m++ {
        enc := modExp(m, kp.public.expo, kp.public.primes)
        dec := modExp(enc, kp.private.expo, kp.private.primes)
        if dec != m {
            t.Errorf("roundtrip failed for m=%d: got %d", m, dec)
        }
    }
}
