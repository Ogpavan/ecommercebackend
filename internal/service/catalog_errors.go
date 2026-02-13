package service

import "errors"

var (
	ErrNameRequired          = errors.New("name is required")
	ErrCategoryHasProducts   = errors.New("cannot delete category with products")
	ErrPriceMustBePositive   = errors.New("price must be greater than 0")
	ErrStockCannotBeNegative = errors.New("stock cannot be negative")
	ErrCategoryNotFound      = errors.New("category not found")
	ErrInvalidParentCategory = errors.New("invalid parent category")
)
