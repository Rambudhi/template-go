package utils

type PaginationStruct struct {
	Limit int64 `query:"limit" db:"limit"`
	Page  int64 `query:"page" db:"page"`
}

func (p *PaginationStruct) DefaultPagination() {
	if p.Limit < 1 {
		p.Limit = 10
	}
	if p.Page < 1 {
		p.Page = 1
	}

	if p.Limit > 1000 {
		p.Limit = 1000
	}
}
