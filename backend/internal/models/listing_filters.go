package models

type ListingFilters struct {
	Page     int
	Limit    int
	Search   string
	Category string
}
