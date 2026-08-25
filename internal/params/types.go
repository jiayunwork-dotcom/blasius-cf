package params

type LocalInput struct {
	U  float64 `json:"U"`
	Nu float64 `json:"nu"`
	X  float64 `json:"x"`
}

type PlateInput struct {
	U  float64 `json:"U"`
	Nu float64 `json:"nu"`
	L  float64 `json:"L"`
}

type LocalResult struct {
	U         float64 `json:"U"`
	Nu        float64 `json:"nu"`
	X         float64 `json:"x"`
	ReX       float64 `json:"Re_x"`
	Cf        float64 `json:"cf"`
	Delta     float64 `json:"delta"`
	DeltaStar float64 `json:"delta_star"`
	Theta     float64 `json:"theta"`
	Ratio     float64 `json:"delta_star_over_theta"`
}

type PlateResult struct {
	U         float64 `json:"U"`
	Nu        float64 `json:"nu"`
	L         float64 `json:"L"`
	ReL       float64 `json:"Re_L"`
	CF        float64 `json:"C_F"`
	Laminar   bool    `json:"laminar"`
	Threshold float64 `json:"transition_threshold"`
}
