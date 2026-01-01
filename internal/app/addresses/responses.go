package addresses

type AddressResponse struct {
	Address     string `json:"address"`
	VillageId   string `json:"villageId"`
	Village     string `json:"village"`
	ParishId    string `json:"parishId"`
	Parish      string `json:"parish"`
	SubCountyId string `json:"subCountyId"`
	SubCounty   string `json:"subCounty"`
	County      string `json:"county"`
	CountyId    string `json:"countyId"`
	District    string `json:"district"`
	DistrictId  string `json:"districtId"`
	CountryId   string `json:"countryId"`
	Country     string `json:"country"`
}
