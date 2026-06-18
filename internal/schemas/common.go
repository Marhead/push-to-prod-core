package schemas

type APIResponse struct {
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

type Pagination struct {
	CurrentPage   int   `json:"currentPage"`
	ContentLength int   `json:"contentLength"`
	TotalPages    int   `json:"totalPages"`
	TotalLength   int64 `json:"totalLength"`
}
