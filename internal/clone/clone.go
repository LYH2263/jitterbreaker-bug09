package clone

func Strings(in []string) []string {
	if in == nil {
		return nil
	}
	o := make([]string, len(in))
	copy(o, in)
	return o
}
