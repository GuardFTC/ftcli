// Package base64 @Author:冯铁城 [17615007230@163.com] 2026-12-22 10:00:00
package base64

import (
	b64 "encoding/base64"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"github.com/spf13/cobra"
)

// flag变量
var (
	encode bool
	decode bool
	file   string
)

// NewBase64Command 创建base64命令
func NewBase64Command() *cobra.Command {

	//1.设置Flags
	base64Cmd.Flags().BoolVarP(&encode, "encode", "e", false, "Base64编码（默认从剪贴板读取，-f 从文件读取）")
	base64Cmd.Flags().BoolVarP(&decode, "decode", "d", false, "Base64解码（默认从剪贴板读取，-f 从文件读取）")
	base64Cmd.Flags().StringVarP(&file, "file", "f", "", "从文件读取内容")

	//2.返回
	return base64Cmd
}

// base64Cmd base64命令
var base64Cmd = &cobra.Command{
	Use:   "base64",
	Short: "base64 encode/decode tool",
	Run: func(cmd *cobra.Command, args []string) {

		//1.根据flag执行对应操作
		switch {
		case encode:
			runEncode()
		case decode:
			runDecode()
		default:
			fmt.Println("请指定操作: -e 编码 / -d 解码")
		}
	},
}

// 执行Base64编码
func runEncode() {

	//1.读取输入内容
	input, err := readInput()
	if err != nil {
		fmt.Printf("错误: %v\n", err)
		return
	}
	if input == "" {
		fmt.Println("错误: 输入内容为空")
		return
	}

	//2.Base64编码
	encoded := b64.StdEncoding.EncodeToString([]byte(input))

	//3.解码验证
	decoded, err := b64.StdEncoding.DecodeString(encoded)
	match := err == nil && string(decoded) == input

	//4.复制到剪贴板
	clipErr := copyToClipboard(encoded)

	//5.打印结果
	printEncodeResult(encoded, match, clipErr)
}

// 执行Base64解码
func runDecode() {

	//1.读取输入内容
	input, err := readInput()
	if err != nil {
		fmt.Printf("错误: %v\n", err)
		return
	}
	if input == "" {
		fmt.Println("错误: 输入内容为空")
		return
	}

	//2.Base64解码
	decoded, err := b64.StdEncoding.DecodeString(input)
	if err != nil {
		fmt.Printf("解码失败: %v\n", err)
		return
	}

	//3.重新编码验证
	reEncoded := b64.StdEncoding.EncodeToString(decoded)
	match := reEncoded == input

	//4.复制到剪贴板
	clipErr := copyToClipboard(string(decoded))

	//5.打印结果
	printDecodeResult(string(decoded), match, clipErr)
}

// 读取输入内容（优先从文件读取，否则从剪贴板读取）
func readInput() (string, error) {

	//1.如果指定了文件则从文件读取
	if file != "" {
		return readFromFile(file)
	}

	//2.否则从剪贴板读取
	return readFromClipboard()
}

// 从文件读取内容
func readFromFile(path string) (string, error) {

	//1.校验文件是否存在
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return "", fmt.Errorf("文件不存在: %s", path)
	}

	//2.读取文件内容
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("读取文件失败: %w", err)
	}

	//3.返回去除首尾空白的内容
	return strings.TrimSpace(string(data)), nil
}

// 从系统剪贴板读取内容
func readFromClipboard() (string, error) {

	//1.根据系统选择读取命令
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("pbpaste")
	case "windows":
		cmd = exec.Command("powershell", "-Command", "Get-Clipboard")
	default:
		cmd = exec.Command("xclip", "-selection", "clipboard", "-o")
	}

	//2.执行命令获取剪贴板内容
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("读取剪贴板失败: %w", err)
	}

	//3.打印来源提示
	fmt.Println(">>> 已从剪贴板读取内容")

	//4.返回去除首尾空白的内容
	return strings.TrimSpace(string(output)), nil
}

// 复制内容到系统剪贴板
func copyToClipboard(content string) error {

	//1.根据系统选择复制命令
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("pbcopy")
	case "windows":
		cmd = exec.Command("clip")
	default:
		cmd = exec.Command("xclip", "-selection", "clipboard")
	}

	//2.写入内容到命令标准输入
	cmd.Stdin = strings.NewReader(content)

	//3.执行复制
	return cmd.Run()
}

// 打印编码结果
func printEncodeResult(encoded string, match bool, clipErr error) {

	//1.打印分割线和标题
	fmt.Println("================================================================================")
	fmt.Println("Base64 编码结果")
	fmt.Println("================================================================================")

	//2.打印编码内容
	fmt.Printf("编码结果     :\n%s\n", encoded)

	//3.打印验证结果
	fmt.Println("--------------------------------------------------------------------------------")
	if match {
		fmt.Println("解码验证     :  ✓ 匹配")
	} else {
		fmt.Println("解码验证     :  ✗ 不匹配")
	}

	//4.打印剪贴板状态
	if clipErr != nil {
		fmt.Printf("剪贴板       :  ✗ 复制失败 (%v)\n", clipErr)
	} else {
		fmt.Println("剪贴板       :  ✓ 已复制")
	}

	//5.打印底部分割线
	fmt.Println("================================================================================")
}

// 打印解码结果
func printDecodeResult(decoded string, match bool, clipErr error) {

	//1.打印分割线和标题
	fmt.Println("================================================================================")
	fmt.Println("Base64 解码结果")
	fmt.Println("================================================================================")

	//2.打印解码内容
	fmt.Printf("解码结果     :\n%s\n", decoded)

	//3.打印验证结果
	fmt.Println("--------------------------------------------------------------------------------")
	if match {
		fmt.Println("重编码验证   :  ✓ 匹配")
	} else {
		fmt.Println("重编码验证   :  ✗ 不匹配")
	}

	//4.打印剪贴板状态
	if clipErr != nil {
		fmt.Printf("剪贴板       :  ✗ 复制失败 (%v)\n", clipErr)
	} else {
		fmt.Println("剪贴板       :  ✓ 已复制")
	}

	//5.打印底部分割线
	fmt.Println("================================================================================")
}
