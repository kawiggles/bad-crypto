package main

import (
	"math/rand/v2"
	"math"
	"fmt"
	"strconv"
)

func main() {
	keypair := genKeyPair()
	number := rand.IntN(1000)
	
	fmt.Println("Key prime product: " + strconv.FormatInt(keypair.public.primes, 10))
	fmt.Println("Public key: " + strconv.FormatInt(keypair.public.expo, 10))
	fmt.Println("Private key: " + strconv.FormatInt(keypair.private.expo, 10))

	fmt.Println("Number to encrypt: " + strconv.Itoa(number))
	encrypted := modExp(int64(number), keypair.public.expo, keypair.public.primes)
	fmt.Println("Number encrypted: " + strconv.Itoa(int(encrypted)))
	decrypted := modExp(int64(encrypted), keypair.private.expo, keypair.private.primes)
	fmt.Println("Number decrypted: " + strconv.Itoa(int(decrypted)))
}

type pair struct {
	public key
	private key
}

type key struct {
	primes int64
	expo int64
}

func genKeyPair() pair {
	var p int64 = genPrime()
	var q int64 = genPrime()
	n := p * q
	eul := (p - 1) * (q - 1)
	e_expo := genCryptExpo(eul)
	d_expo := genDecryptExpo(eul, e_expo)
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

// finds greatest common denominator
func gcd(a, b int64) int64 {
	if a == 0 {
		return int64(b)
	}
	return gcd(b % a, a)
}

func extGcd(a, b int64) (int64, int64, int64) {
	if a == 0 {
		return b, 0, 1
	}
	g, x, y := extGcd(b % a, a)
	return g, y - (b / a) * x, x
}

// chooses an encryption exponent from Euler Totient Function
func genCryptExpo(eul int64) int64 {
	for {
		expo := rand.Int64N(eul - 1) + 1
		if gcd(expo, eul) == 1 {
			return expo
		}
	}
}

func genDecryptExpo(eul int64, e int64) int64 {
	_, x, _ := extGcd(e, eul)
	return (x % eul + eul) % eul
}

func modExp(base, exp, mod int64) int64 {
	result := int64(1)
	base %= mod
	for exp > 0 {
		if exp % 2 == 1 {
			result = result * base % mod
		}
		exp /= 2
		base = base * base % mod
	}
	return result
}

func testPrime(num int64) bool {
	s, d := decompose(num - 1)
	a := rand.Int64N(num - 4) + 2
	x := modExp(a, d, num)
	if x == 1 || x  == num - 1 {
		return true
	} else {
		newx := x
		for i := 1; i < s; i++ {
			newx = modExp(newx, 2, num)
			if newx == 1 {
				return false
			} else if int64(newx) == num - 1 {
				return true
			}
		}
	}
	return false
}

func genPrime() int64 {
	isPrime := false
	var prime int64;
	for isPrime == false {
		couldBePrime := true
		num := rand.Int64N(math.MaxInt32 - 2) + 2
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

func decompose(n int64) (int, int64) {
	if n <= 0 {
		return 0, 0
	}
	var s int = 0
	for n % 2 == 0 {
		s++
		n /= 2
	}
	return s, n
}
