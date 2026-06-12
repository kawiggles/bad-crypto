package main

import(
	"testing"
	"math/big"
)

func TestDecompose(t *testing.T) {
	s, d := decompose(big.NewInt(12))
	if s != 2 || d.Cmp(big.NewInt(3)) != 0 {
		t.Errorf("decompose(12) = (%d, %d), want (2, 3)", s, d)
	}
	s, d = decompose(big.NewInt(6))
    if s != 1 || d.Cmp(big.NewInt(3)) != 0 {
        t.Errorf("decompose(6) = (%d, %d), want (1, 3)", s, d)
    }
}

func TestModExp(t *testing.T) {
	got := modExp(big.NewInt(2), big.NewInt(10), big.NewInt(1000))
	if got.Cmp(big.NewInt(24)) != 0 {
		t.Errorf("modExp(2, 10, 1000) = %d, want 24", got)
	}
}


func TestRoundtrip(t *testing.T) {
    kp := genKeyPair()
    for m := big.NewInt(2); m.Cmp(big.NewInt(100)) == -1; m.Add(m, big.NewInt(1)) {
        enc := modExp(m, kp.public.expo, kp.public.primes)
        dec := modExp(enc, kp.private.expo, kp.private.primes)
        if dec != m {
            t.Errorf("roundtrip failed for m=%d: got %d", m, dec)
        }
    }
}
