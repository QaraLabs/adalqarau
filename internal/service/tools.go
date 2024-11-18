package service

func float64Value(f *float64) float64 {
	if f != nil {
		return float64(*f)
	}
	return 0
}
