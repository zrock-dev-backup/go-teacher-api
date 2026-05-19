package models

type Teacher struct {
	ID             int             `json:"teacher_id"`
	Title          string          `json:"teacher_title"`
	FirstName      string          `json:"teacher_first_name"`
	LastName       string          `json:"teacher_last_name"`
	Timezone       string          `json:"teacher_timezone"`
	EmploymentType EmploymentType  `json:"employment_type"`
	Qualifications []Qualification `json:"teacher_qualifications"`
	IsDeleted      bool            `json:"-"` // Used for soft deletion
}

type EmploymentType struct {
	ID   string `json:"employment_type_id"`
	Name string `json:"employment_type_name"`
}

type Qualification struct {
	ID string `json:"qualification_id"`
}
