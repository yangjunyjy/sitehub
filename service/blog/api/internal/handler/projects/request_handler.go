package projects

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func parseProjectQuery(r *http.Request, req any) error {
	if err := httpx.ParseForm(r, req); err != nil {
		return status.Error(codes.InvalidArgument, "专栏查询参数无效")
	}
	return nil
}

func parseProjectBody(r *http.Request, req any) error {
	// IDs and nested directory edits must come from one JSON document.
	decoder := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 8<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(req); err != nil || decoder.Decode(new(any)) != io.EOF {
		return status.Error(codes.InvalidArgument, "专栏请求格式无效，请检查字段和数值范围")
	}
	return nil
}
