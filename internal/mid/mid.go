package mid

// Window returns an independent copy of the s[i:j] subslice so that
// mutating the returned window never affects the original backing array.
func Window(s []byte, i, j int) []byte {
	w := make([]byte, j-i)
	copy(w, s[i:j])
	return w
}
