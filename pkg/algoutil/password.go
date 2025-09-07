package algoutil

import (
	"bytes"
	"crypto/sha1"
	"encoding/base64"
	"fmt"
	"strings"

	"github.com/pborman/uuid"
)

// passwordHash 对给定的密码和盐值进行哈希处理
// 第一次哈希：salt + pwd + salt 的SHA1值
// 第二次哈希：pwd + salt + 第一次哈希结果 + salt + pwd 的SHA1值
// 最后将第二次哈希结果转换为16进制字符串并进行base64编码
func passwordHash(pwd, salt string) string {
	buf := &bytes.Buffer{}
	// 构造第一次哈希的输入: salt + pwd + salt
	fmt.Fprintf(buf, "%s%s%s", salt, pwd, salt)
	result1 := sha1.Sum(buf.Bytes())

	buf.Reset()

	// 构造第二次哈希的输入: pwd + salt + result1(16进制格式) + salt + pwd
	fmt.Fprintf(buf, "%s%s%x%s%s", pwd, salt, result1, salt, pwd)
	result2 := sha1.Sum(buf.Bytes())

	buf.Reset()
	// 将result2格式化为16进制字符串
	fmt.Fprintf(buf, "%x", result2)
	// 对16进制字符串进行base64编码
	return base64.StdEncoding.EncodeToString(buf.Bytes())
}

// PasswordHash 接受一个密码，使用UUID生成盐值，并返回哈希值和盐值
// 哈希算法格式: sha1.Sum(pwd + salt + sha1.Sum(salt + pwd + salt) + salt + pwd)
func PasswordHash(pwd string) (hash, salt string) {
	// 生成UUID并去除其中的"-"作为盐值
	salt = strings.Replace(uuid.New(), "-", "", -1)
	// 使用passwordHash函数计算哈希值
	hash = passwordHash(pwd, salt)
	return hash, salt
}

// VerifyPassword 验证给定的密码、盐值和哈希值是否匹配
func VerifyPassword(pwd, salt, hash string) bool {
	// 重新计算密码和盐值的哈希值并与给定的哈希值比较
	return passwordHash(pwd, salt) == hash
}
