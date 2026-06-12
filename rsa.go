package main

import (
	"crypto/rand"
	"math"
	"math/big"
	"fmt"
)

func main() {
	text := big.NewInt(42)
	pair := genKeyPair()

	fmt.Println("Keypair:")
	fmt.Printf("\tPrime: %d\n", pair.public.primes)
	fmt.Printf("\tPublic Key: %d\n", pair.public.expo)
	fmt.Printf("\tPrivate Key: %d\n", pair.private.expo)

	enc := new(big.Int).Exp(text, pair.public.expo, pair.public.primes)
	fmt.Println("Encoded message is " + enc.String())
	dec := new(big.Int).Exp(enc, pair.private.expo, pair.private.primes)
	fmt.Println("Decoded message is " + dec.String())
}

type pair struct {
	public key
	private key
}

type key struct {
	primes *big.Int
	expo *big.Int
}

func genKeyPair() pair {
	fmt.Println("Generating prime p")
	p := genPrime()
	fmt.Println("Generating prime q")
	q := genPrime()
	fmt.Println("Primes generated")
	n := new(big.Int).Mul(p, q)
	pdiff := new(big.Int).Sub(p, big.NewInt(1))
	qdiff := new(big.Int).Sub(q, big.NewInt(1))
	eul := new(big.Int).Mul(pdiff, qdiff)
	e_expo := genCryptExpo(eul)
	d_expo := new(big.Int).ModInverse(e_expo, eul)

	return pair {
		public: key {
			primes: n,
			expo: e_expo,
		},
		private: key {
			primes: n,
			expo: d_expo,
		},
	}
}

// chooses an encryption exponent from Euler Totient Function
func genCryptExpo(eul *big.Int) *big.Int {
	for {
		expo, _ := rand.Int(rand.Reader, big.NewInt(math.MaxInt32))
		if new(big.Int).GCD(nil, nil, expo, eul).Cmp(big.NewInt(1)) == 0 {
			return expo
		}
	}
}

func testPrime(num *big.Int) bool {
	s, d := decompose(new(big.Int).Sub(num, big.NewInt(1)))
	diff := new(big.Int).Sub(num, big.NewInt(4))
	a, _ := rand.Int(rand.Reader, diff)
	a.Add(a, big.NewInt(2))
	x := new(big.Int).Exp(a, d, num)
	if x.Cmp(big.NewInt(1)) == 0 || x.Cmp(new(big.Int).Sub(num, big.NewInt(1))) == 0 {
		return true
	} else {
		newx := x
		for i := 1; i < s; i++ {
			newx = new(big.Int).Exp(newx, big.NewInt(2), num)
			if newx.Cmp(big.NewInt(1)) == 0 {
				return false
			} else if newx.Cmp(new(big.Int).Sub(num, big.NewInt(1))) == 0 {
				return true
			}
		}
	}
	return false
}

func genPrime() *big.Int {
	isPrime := false
	var prime *big.Int;
	for isPrime == false {
		couldBePrime := true
		num, _ := rand.Int(rand.Reader, big.NewInt(math.MaxInt64))
		for i := 0; i < 10 && couldBePrime == true; i++ {
			couldBePrime = testPrime(num)
		}
		if couldBePrime == true {
			isPrime = true
			prime = num
		}
	}
	return prime
}

func decompose(n *big.Int) (int, *big.Int) {
	if n.Cmp(big.NewInt(-1)) == -1 || n.Cmp(big.NewInt(-1)) == 0 {
		return 0, big.NewInt(0)
	}
	s := 0
	for new(big.Int).Mod(n, big.NewInt(2)).Cmp(big.NewInt(0)) == 0 {
		s++
		n.Quo(n, big.NewInt(2))
	}
	return s, n
}
