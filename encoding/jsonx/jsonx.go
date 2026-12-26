// Package jsonx 提供便捷、高性能的 JSON 编解码与原子文件读写封装。
//
// 底层采用 bytedance/sonic（见 docs/decisions/0002-jsonx-backend-sonic.md），
// 但对外不暴露任何三方库类型，后续替换实现时调用方无需修改代码。
package jsonx

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/bytedance/sonic"
)

// RawMessage 为标准库 json.RawMessage 的别名，便于延迟解析而不泄露三方类型。
type RawMessage = json.RawMessage

// Number 为标准库 json.Number 的别名，便于精确处理数字。
type Number = json.Number

var (
	// api 关闭 HTML 转义并启用键排序（与标准库 encoding/json 输出确定性对齐）。
	api = sonic.Config{
		EscapeHTML:  false,
		SortMapKeys: true,
	}.Froze()

	// strictAPI 在解析时拒绝未知字段，防止拼错字段名静默丢失。
	strictAPI = sonic.Config{
		EscapeHTML:            false,
		SortMapKeys:           true,
		DisallowUnknownFields: true,
	}.Froze()
)

// Unmarshal 将 JSON 字节切片反序列化为类型 T。
func Unmarshal[T any](data []byte) (T, error) {
	var v T
	if err := api.Unmarshal(data, &v); err != nil {
		return v, err
	}
	return v, nil
}

// UnmarshalString 将 JSON 字符串反序列化为类型 T。
func UnmarshalString[T any](s string) (T, error) {
	var v T
	if err := api.UnmarshalFromString(s, &v); err != nil {
		return v, err
	}
	return v, nil
}

// UnmarshalStrict 以严格模式将 JSON 字节切片反序列化为类型 T：
// 遇到结构体中未定义的字段会返回错误。
func UnmarshalStrict[T any](data []byte) (T, error) {
	var v T
	if err := strictAPI.Unmarshal(data, &v); err != nil {
		return v, err
	}
	return v, nil
}

// Marshal 将 v 序列化为 JSON 字节切片（不转义 <、>、&）。
func Marshal(v any) ([]byte, error) {
	return api.Marshal(v)
}

// MarshalString 将 v 序列化为 JSON 字符串（不转义 <、>、&）。
func MarshalString(v any) (string, error) {
	return api.MarshalToString(v)
}

// Pretty 返回带双空格缩进的 JSON 字符串（不转义 <、>、&，键按字典序稳定输出）。
// 若序列化失败，返回错误描述字符串而不会 panic。
func Pretty(v any) string {
	data, err := api.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Sprintf("<jsonx.Pretty error: %v>", err)
	}
	return string(data)
}

// ReadFile 读取指定路径的 JSON 文件并反序列化为类型 T。
func ReadFile[T any](path string) (T, error) {
	var v T
	// #nosec G304 -- 通用库函数，文件路径由调用方传入并负责边界校验。
	data, err := os.ReadFile(path)
	if err != nil {
		return v, err
	}
	return Unmarshal[T](data)
}

// WriteFile 将 v 以格式化 JSON（带结尾换行）原子写入 path，并设置权限 perm。
// 写入过程通过同目录临时文件 + Sync + Close + Rename 完成，失败时自动清理临时文件。
// 注意：若 path 为符号链接，os.Rename 会替换符号链接本身而非写入其目标文件。
func WriteFile(path string, v any, perm fs.FileMode) (retErr error) {
	data, err := api.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')

	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".jsonx-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer func() {
		if retErr != nil {
			_ = os.Remove(tmpName)
		}
	}()

	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Chmod(perm); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, path)
}
