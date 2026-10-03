// Package httpadapter is the driving (inbound) HTTP adapter: it translates
// REST requests into calls on the in.GetPositionUseCase port and knows
// nothing about where positions actually come from.
package httpadapter

import (
	"net/http"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	"iss-tracker-server/internal/adapter/in/http/pb"
	"iss-tracker-server/internal/core/domain"
	"iss-tracker-server/internal/core/port/in"
)

// protobufContentType is the media type for the binary protobuf wire format,
// per https://github.com/protocolbuffers/protobuf/blob/main/docs/content_types.md.
const protobufContentType = "application/x-protobuf"

type Handler struct {
	useCase in.GetPositionUseCase
}

func NewHandler(useCase in.GetPositionUseCase) *Handler {
	return &Handler{useCase: useCase}
}

func (h *Handler) GetPosition(w http.ResponseWriter, r *http.Request) {
	pos, err := h.useCase.GetPosition(r.Context())
	if err != nil {
		http.Error(w, "failed to retrieve ISS position", http.StatusBadGateway)
		return
	}

	writeProto(w, toProtoPosition(pos))
}

func (h *Handler) HealthCheck(w http.ResponseWriter, _ *http.Request) {
	writeProto(w, &pb.HealthStatus{Status: "ok"})
}

func writeProto(w http.ResponseWriter, msg proto.Message) {
	body, err := proto.Marshal(msg)
	if err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", protobufContentType)
	_, _ = w.Write(body)
}

func toProtoPosition(pos domain.Position) *pb.Position {
	return &pb.Position{
		Latitude:    pos.Latitude,
		Longitude:   pos.Longitude,
		AltitudeKm:  pos.AltitudeKM,
		VelocityKph: pos.VelocityKPH,
		Visibility:  pos.Visibility,
		Timestamp:   timestamppb.New(pos.Timestamp),
	}
}
