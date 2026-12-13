// Package version 集中维护 SSHPad 的版本号与更新相关常量。
// 版本号格式为 YY.M.D（年.月.日），例如 26.12.13 表示 2026 年 12 月 13 日。
package version

const (
	// Version 当前应用版本号，格式 YY.M.D。
	Version = "26.12.13"

	// AppName 产品名称。
	AppName = "SSHPad"

	// UpdateCheckURL 版本更新检查接口。
	UpdateCheckURL = "https://sshpad.ctxcode.cn/APIupdate/SSHPad"

	// UpdateDownloadURL 最新安装包下载地址。
	UpdateDownloadURL = "https://sshpad.ctxcode.cn/APIupdate/SSHPad/SSHPad-x64-installer.exe"

	// OfficialUpdateURL 官方更新页地址。
	OfficialUpdateURL = "https://github.com/HacknetApex/SSHPad/releases/latest"
)

// UserAgent 更新检查请求使用的 User-Agent。
func UserAgent() string {
	return AppName + "/" + Version
}
