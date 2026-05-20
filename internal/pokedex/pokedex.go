package pokedex

// Used by the GetPokemon Api call - uneccessary data omitted
type Pokemon struct {
	Name           string `json:"name"`
	BaseExperience int    `json:"base_experience"`
	Height         int    `json:"height"`
	Weight         int    `json:"weight"`
	Stats          []struct {
		BaseStat int `json:"base_stat"`
		Effort   int `json:"effort"`
		Stat     struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"stat"`
	} `json:"stats"`
	Types []struct {
		Slot int `json:"slot"`
		Type struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"type"`
	} `json:"types"`
}

type Pokedex struct {
	Pokedex map[string]Pokemon
}

func NewPokedex() *Pokedex {
	p := &Pokedex{ // Creates a struct literal and assigns it a memory address
		Pokedex: make(map[string]Pokemon),
	}
	return p
}

func (p *Pokedex) Add(key string, val Pokemon) {
	p.Pokedex[key] = val
}

func (p *Pokedex) Get(key string) (Pokemon, bool) {
	result, ok := p.Pokedex[key]
	return result, ok
}

func (p *Pokedex) GetAllPokemon() []string {
	result := make([]string, 0, len(p.Pokedex))
	for _, val := range p.Pokedex {
		result = append(result, val.Name)
	}
	return result
}
