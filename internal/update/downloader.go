package update

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/sshgo/sshgo-desktop/internal/version"
)

// Download 下载最新安装包到系统临时目录，返回本地文件路径。
// progress 回调会持续报告已下载字节数与总字节数（总长度未知时为 -1）。
func Download(progress func(downloaded, total int64)) (string, error) {
	client := &http.Client{Timeout: 15 * time.Minute}
	req, err := http.NewRequest(http.MethodGet, version.UpdateDownloadURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", version.UserAgent())

	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("连接更新服务器失败：%w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("下载更新包失败：服务器返回状态码 %d", resp.StatusCode)
	}

	total := resp.ContentLength
	target := filepath.Join(os.TempDir(), "SSHPad-update-setup.exe")
	tmp := target + ".part"
	_ = os.Remove(tmp)

	file, err := os.Create(tmp)
	if err != nil {
		return "", fmt.Errorf("创建更新包临时文件失败：%w", err)
	}

	written := int64(0)
	buf := make([]byte, 64*1024)
	lastReport := time.Now()
	for {
		n, readErr := resp.Body.Read(buf)
		if n > 0 {
			if _, writeErr := file.Write(buf[:n]); writeErr != nil {
				_ = file.Close()
				_ = os.Remove(tmp)
				return "", fmt.Errorf("写入更新包失败：%w", writeErr)
			}
			written += int64(n)
			if progress != nil && (time.Since(lastReport) >= 120*time.Millisecond || (total > 0 && written >= total)) {
				progress(written, total)
				lastReport = time.Now()
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			_ = file.Close()
			_ = os.Remove(tmp)
			return "", fmt.Errorf("下载更新包中断：%w", readErr)
		}
	}

	if err := file.Close(); err != nil {
		_ = os.Remove(tmp)
		return "", fmt.Errorf("保存更新包失败：%w", err)
	}
	if total > 0 && written != total {
		_ = os.Remove(tmp)
		return "", fmt.Errorf("更新包下载不完整：已下载 %d / %d 字节", written, total)
	}
	if progress != nil {
		progress(written, total)
	}

	_ = os.Remove(target)
	if err := os.Rename(tmp, target); err != nil {
		_ = os.Remove(tmp)
		return "", fmt.Errorf("保存更新包失败：%w", err)
	}
	return target, nil
}
