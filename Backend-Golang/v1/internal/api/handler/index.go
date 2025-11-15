package handler

import "github.com/PPunyapatt/Queue-System/v1/internal/service"

type ApiHandler struct {
	QueueService service.QueueService
}

func ServiceNew(QueueService service.QueueService) *ApiHandler {
	return &ApiHandler{QueueService}
}
