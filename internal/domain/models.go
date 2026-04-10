package domain

// AuthRequest/Response — Keystone
type AuthRequest struct {
	Auth AuthBody `json:"auth"`
}

type AuthBody struct {
	Identity Identity `json:"identity"`
	Scope    Scope    `json:"scope"`
}

type Identity struct {
	Methods  []string `json:"methods"`
	Password Password `json:"password"`
}

type Password struct {
	User User `json:"user"`
}

type User struct {
	Name     string `json:"name"`
	Domain   Domain `json:"domain"`
	Password string `json:"password"`
}

type Domain struct {
	ID string `json:"id"`
}

type Scope struct {
	Project Project `json:"project"`
}

type Project struct {
	Name   string `json:"name"`
	Domain Domain `json:"domain"`
}

// Server — Nova
type CreateServerRequest struct {
	Server ServerBody `json:"server"`
}

type ServerBody struct {
	Name      string    `json:"name"`
	ImageRef  string    `json:"imageRef"`
	FlavorRef string    `json:"flavorRef"`
	Networks  []Network `json:"networks"`
}

type Network struct {
	UUID string `json:"uuid"`
}

type ServerResponse struct {
	Server ServerDetails `json:"server"`
}

type Link struct {
	Rel  string `json:"rel"`
	Href string `json:"href"`
}

type SecurityGroup struct {
	Name string `json:"name"`
}

type ServerDetails struct {
	ID             string          `json:"id"`
	Links          []Link          `json:"links"`
	DiskConfig     string          `json:"OS-DCF:diskConfig"`
	SecurityGroups []SecurityGroup `json:"security_groups"`
	AdminPass      string          `json:"adminPass"`
}

type Server struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}
