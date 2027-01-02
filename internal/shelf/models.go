package shelf

type Shelf struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	Kind    string `json:"kind"`
	BuiltIn bool   `json:"builtIn"`
}

type ShelfRule struct {
	Field    string `json:"field"`
	Operator string `json:"operator"`
	Value    string `json:"value"`
}

type CreateShelfInput struct {
	Name  string      `json:"name"`
	Kind  string      `json:"kind"`
	Rules []ShelfRule `json:"rules"`
}
