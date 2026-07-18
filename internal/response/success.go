package response

type SuccessResponse struct {
	Data any `json:"data"`
}

func Success(data any) SuccessResponse {
	return SuccessResponse{Data: data}
}
