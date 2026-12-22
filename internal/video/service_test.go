package video

import (
	"bytes"
	"testing"
)

// TestValidateMP4 测试合法的 MP4 文件头
func TestValidateMP4(t *testing.T) {

	// 1. 准备测试数据
	data := []byte{
		0x00, 0x00, 0x00, 0x20,
		'f', 't', 'y', 'p',
	}

	// 2. 创建一个可以读取和移动位置的数据源
	src := bytes.NewReader(data)

	// 3. 调用需要测试的函数
	err := validateMP4(src)

	// 4. 判断实际结果是否符合预期
	if err != nil {
		t.Errorf("期望校验成功，实际返回错误：%v", err)
	}
}
