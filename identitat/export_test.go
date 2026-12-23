package identitat

// CodiTOTP gives the external tests the code of a secret at time t.
func CodiTOTP(secret []byte, t int64) string { return codiTOTP(secret, t/totpPas, totpXifres) }

// LentesMax gives the external tests the bound of slow hashes of sign-ins.
const LentesMax = lentesMax
