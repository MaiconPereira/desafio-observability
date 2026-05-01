package zipcode

func IsValid(cep string) bool {
	if len(cep) != 8 {
		return false
	}

	for _, char := range cep {
		if char < '0' || char > '9' {
			return false
		}
	}

	return true
}
