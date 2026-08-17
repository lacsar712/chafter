package mid

// Window returns a subslice that aliases the original backing array.
func Window(s []byte, i, j int) []byte {
	return s[i:j]
}
