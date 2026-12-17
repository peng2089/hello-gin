package httpx

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"reflect"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

// Response 统一响应结构
type Response struct {
	Code      int               `json:"code"`
	Message   string            `json:"message"`
	Data      interface{}       `json:"data,omitempty"`
	Details   map[string]string `json:"details,omitempty"`
	RequestID string            `json:"request_id,omitempty"`
}

// codedError 可由领域/应用错误实现，用于错误码与 HTTP 状态映射
type codedError interface {
	error
	HTTPStatus() int
	BizCode() int
}

// Success 成功响应（业务码 0）
func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code:      0,
		Message:   "ok",
		Data:      data,
		RequestID: GetRequestID(c),
	})
}

// SuccessWithMessage 带自定义提示的成功响应
func SuccessWithMessage(c *gin.Context, message string, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code:      0,
		Message:   message,
		Data:      data,
		RequestID: GetRequestID(c),
	})
}

// Error 失败响应：识别业务错误（含包装错误），未知错误统一 500
func Error(c *gin.Context, err error) {
	writeError(c, err, nil)
}

// ErrorWithDetails 带字段级明细的失败响应
func ErrorWithDetails(c *gin.Context, err error, details map[string]string) {
	writeError(c, err, details)
}

func writeError(c *gin.Context, err error, details map[string]string) {
	var coded codedError
	status := http.StatusInternalServerError
	code := ErrInternalServer.Code
	message := ErrInternalServer.Message

	if errors.As(err, &coded) {
		status = coded.HTTPStatus()
		code = coded.BizCode()
		message = coded.Error()
	}

	// 服务端错误/未知错误记录原始错误，响应体仍保持脱敏
	if status >= http.StatusInternalServerError {
		method, path := "", ""
		if c.Request != nil {
			method, path = c.Request.Method, c.Request.URL.Path
		}
		log.Printf("[error] request_id=%s method=%s path=%s status=%d err=%v",
			GetRequestID(c), method, path, status, err)
	}

	c.JSON(status, Response{
		Code:      code,
		Message:   message,
		Details:   details,
		RequestID: GetRequestID(c),
	})
}

// BindError 处理参数绑定/校验错误：
// 校验错误按请求结构体的 json tag 输出字段级中文明细；其余情况返回请求体格式错误
func BindError(c *gin.Context, req interface{}, err error) {
	var ve validator.ValidationErrors
	if errors.As(err, &ve) && len(ve) > 0 {
		reqType := reflect.TypeOf(req)
		details := make(map[string]string, len(ve))
		for _, fe := range ve {
			details[jsonFieldName(reqType, fe)] = validationMessage(fe)
		}
		ErrorWithDetails(c, ErrBadRequest, details)
		return
	}
	ErrorWithDetails(c, ErrBadRequest, map[string]string{"body": "请求体格式错误"})
}

// jsonFieldName 根据请求结构体的 json tag 计算字段路径（支持嵌套结构体）
func jsonFieldName(reqType reflect.Type, fe validator.FieldError) string {
	parts := strings.Split(fe.StructNamespace(), ".")
	if len(parts) > 1 && reqType != nil {
		cur := reqType
		names := make([]string, 0, len(parts)-1)
		for _, fieldName := range parts[1:] {
			for cur.Kind() == reflect.Ptr {
				cur = cur.Elem()
			}
			// 处理切片/数组元素（如 Items[0]）
			fieldName = strings.SplitN(fieldName, "[", 2)[0]
			for cur.Kind() == reflect.Slice || cur.Kind() == reflect.Array {
				cur = cur.Elem()
				for cur.Kind() == reflect.Ptr {
					cur = cur.Elem()
				}
			}
			if cur.Kind() != reflect.Struct {
				names = nil
				break
			}
			sf, ok := cur.FieldByName(fieldName)
			if !ok {
				names = nil
				break
			}
			names = append(names, jsonTagName(sf))
			cur = sf.Type
		}
		if len(names) > 0 {
			return strings.Join(names, ".")
		}
	}
	return lowerFirst(fe.Field())
}

func jsonTagName(sf reflect.StructField) string {
	name := strings.Split(sf.Tag.Get("json"), ",")[0]
	if name == "" || name == "-" {
		return lowerFirst(sf.Name)
	}
	return name
}

func lowerFirst(field string) string {
	if field == "" {
		return field
	}
	return strings.ToLower(field[:1]) + field[1:]
}

// validationMessage 将 validator 标签转换为可读中文提示
func validationMessage(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "不能为空"
	case "email":
		return "邮箱格式不正确"
	case "min":
		return fmt.Sprintf("长度不能小于 %s", fe.Param())
	case "max":
		return fmt.Sprintf("长度不能大于 %s", fe.Param())
	case "len":
		return fmt.Sprintf("长度必须为 %s", fe.Param())
	case "oneof":
		return fmt.Sprintf("取值必须为 [%s] 之一", fe.Param())
	case "gte":
		return fmt.Sprintf("不能小于 %s", fe.Param())
	case "lte":
		return fmt.Sprintf("不能大于 %s", fe.Param())
	default:
		return "格式不正确"
	}
}
