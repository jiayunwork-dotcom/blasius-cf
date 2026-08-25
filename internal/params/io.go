package params

import (
	"encoding/json"
	"os"
)

func LoadLocal(path string) (LocalInput, error) {
	var in LocalInput
	b, err := os.ReadFile(path)
	if err != nil {
		return in, err
	}
	if err := json.Unmarshal(b, &in); err != nil {
		return in, err
	}
	return in, nil
}

func LoadPlate(path string) (PlateInput, error) {
	var in PlateInput
	b, err := os.ReadFile(path)
	if err != nil {
		return in, err
	}
	if err := json.Unmarshal(b, &in); err != nil {
		return in, err
	}
	return in, nil
}
