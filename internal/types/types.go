package types


type Admin struct {
	Id           int64  `json:"id"`
	Email        string `json:"email"`
	Password     string `json:"-"`
	TOTPSecret   string `json:"-"`
	Is2FAEnabled bool   `json:"is_2fa_enabled"`
}

type Student struct {
	Id    int64  `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Age   int    `json:"age"`
}