package schema

// otherPkgClash returns a different type that has the same name as clashA.
func otherPkgClash() any {
	type clashA struct{ Y string }
	return clashA{}
}
