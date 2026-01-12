package infectious

import "student_25_adkg/reedsolomon"

// BWCodes Berlekamp-Welch implementation of RS codes
// from this library: https://pkg.go.dev/github.com/HACKERALERT/infectious
// The library has been copy-pasted and this file serves as an adapter
// from the library to the expected interface defined in reedsolomoncode.go
type BWCodes struct {
	fec *FEC
}

func NewBWCodes(k, n int) *BWCodes {
	fec, err := NewFEC(k, n)
	if err != nil {
		panic(err)
	}
	return &BWCodes{
		fec: fec,
	}
}

func (rs *BWCodes) Encode(msg []byte) ([]*reedsolomon.Encoding, error) {
	shares := make([]*reedsolomon.Encoding, rs.fec.Total())
	output := func(s Share) {
		sCopy := s.DeepCopy()
		shares[s.Number] = &reedsolomon.Encoding{
			Idx: int64(sCopy.Number),
			Val: sCopy.Data,
		}
	}

	err := rs.fec.Encode(msg, output)
	return shares, err
}

func (rs *BWCodes) Decode(msg []*reedsolomon.Encoding) ([]byte, error) {
	shares := encodingsToShares(msg)
	res, err := rs.fec.Decode(nil, shares)
	return res, err
}

func encodingsToShares(encodings []*reedsolomon.Encoding) []Share {
	shares := make([]Share, len(encodings))
	for i, encoding := range encodings {
		shares[i] = Share{
			Number: int(encoding.Idx),
			Data:   encoding.Val,
		}
	}
	return shares
}
