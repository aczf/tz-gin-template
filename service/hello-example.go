package service

import (
	"context"
	"fmt"
	"strconv"
	"template/common"
	"time"

	"gorm.io/gorm"
)

// Hello 为示例业务服务，展示显式接收 db 与透传 context.Context 的常规写法。
type Hello struct {
	db *gorm.DB
}

// Hello 校验输入字符串为整数并返回问候语，非整数参数返回 400 业务错误。
func (h *Hello) Hello(_ context.Context, msg string) (string, error) {
	msgInt, err := strconv.Atoi(msg)
	if err != nil {
		return "", common.BadRequest("msg 必须为整数", err)
	}
	return fmt.Sprintf("hello %v times", msgInt), nil
}

// HelloTime 根据传入日期生成示例文本响应。
func (h *Hello) HelloTime(_ context.Context, date time.Time) string {
	return fmt.Sprintf("tomorrow is %v, really?", date.Format("2006-01-02"))
}
