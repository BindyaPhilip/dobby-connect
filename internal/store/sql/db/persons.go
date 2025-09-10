package db

func (p DemographyPerson) FullName() (out string) {
	out = p.FirstName
	if p.MiddleNames.Valid && p.MiddleNames.String != "" {
		out += " " + p.MiddleNames.String
	}
	return out + " " + p.LastName
}