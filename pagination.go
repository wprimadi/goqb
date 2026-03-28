package goqb

import "math"

// PaginateResult holds the result of a paginated query.
type PaginateResult struct {
	TotalRows  int64       `json:"total_rows"`
	TotalPages int         `json:"total_pages"`
	Page       int         `json:"page"`
	PerPage    int         `json:"per_page"`
	Data       interface{} `json:"data"`
}

// Paginate executes a paginated query.
// It runs a COUNT(*) to get total rows, then applies LIMIT/OFFSET and scans into dest.
// dest must be a pointer to a slice of structs.
//
// Example:
//
//	var users []User
//	result, err := qb.Table("users").Where("active = ?", 1).Paginate(1, 10, &users)
//	// result.TotalRows = 42, result.TotalPages = 5, result.Page = 1
func (b *Builder) Paginate(page, perPage int, dest interface{}) (*PaginateResult, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 10
	}

	// Get total count (without LIMIT/OFFSET)
	totalRows, err := b.Count()
	if err != nil {
		return nil, err
	}

	totalPages := int(math.Ceil(float64(totalRows) / float64(perPage)))

	// Apply pagination
	offset := (page - 1) * perPage
	b.Limit(perPage)
	b.Offset(offset)

	// Execute query
	if _, err := b.Get(dest); err != nil {
		return nil, err
	}

	return &PaginateResult{
		TotalRows:  totalRows,
		TotalPages: totalPages,
		Page:       page,
		PerPage:    perPage,
		Data:       dest,
	}, nil
}
