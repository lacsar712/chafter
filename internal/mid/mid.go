package mid

// Window returns an independent copy of s[i:j].
func Window(s []byte, i, j int) []byte {
	out := make([]byte, j-i)
	copy(out, s[i:j])
	return out
}
