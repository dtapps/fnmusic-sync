package main

// fpk 包用户降权：审核要求长期运行的 Web/后台监听进程不得以 root 运行
// （官方 FAQ「可以用 root 权限跑应用吗」：「安装准备确需特权时，应将特权操作
// 限制在必要范围，并在对外提供服务前降到包用户运行」）。
//
// 策略：进程以 root 启动完成特权操作（接管官方 socket、在 /var/run bind、
// chmod、修正包目录属主），在对外提供服务前一次性降权到包用户；之后的请求
// 转发、Web UI、配置写回、日志轮转、数据库读写均以包用户身份进行。
//
// 降权后进程无法对 /var/run 执行 mv，退出时的 socket 恢复由 cmd/main 的
// root stop 分支兜底完成。

import (
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"os/user"
	"strconv"
	"syscall"

	"cnb.cool/dtapp/fnmusic-sync/internal/buildinfo"
)

// maybeDropPrivileges 在 fpk 模式下把 root 进程降权到包用户；其他模式为空操作。
// 仅在构建时注入的 DROP_PRIVILEGES=true 时启用；默认保持 root 运行，
// 否则 appcenter-cli install-local 等需要 root 权限的官方升级命令会失败。
// 必须在所有特权操作完成后、开始对外服务（代理 / Web UI）之前调用。
func maybeDropPrivileges(logger *slog.Logger) error {
	if rt.Mode != ModeFPK || os.Geteuid() != 0 {
		return nil
	}

	if !buildinfo.ShouldDropPrivileges() {
		logger.Info("未开启降权开关，保持 root 身份运行", "参数", "DROP_PRIVILEGES")
		return nil
	}

	uid, gid, name, err := resolvePackageUser()
	if err != nil {
		return err
	}

	// 先以 root 修正包目录属主：历史版本以 root 运行，配置/数据库/日志可能是
	// root 属主，不修正的话降权后无法读写（配置热更新写回、日志轮转重开文件
	// 都会失败）。每次启动都执行，天然覆盖存量安装升级的场景。
	if err := chownAppDirs(uid, gid); err != nil {
		return fmt.Errorf("修正包目录属主失败: %w", err)
	}

	if err := dropProcess(uid, gid); err != nil {
		return err
	}

	logger.Info("已降权到包用户", "用户", name, "uid", uid, "gid", gid)

	return nil
}

// resolvePackageUser 解析包用户：fnOS 会把专用应用用户名通过 TRIM_USERNAME /
// TRIM_RUN_USERNAME 环境变量注入生命周期脚本，本进程继承同名变量。
// 用户名/用户组在 config/privilege 中显式声明为 fnmusic-sync。
func resolvePackageUser() (uid, gid int, name string, err error) {
	name = os.Getenv("TRIM_USERNAME")
	if name == "" {
		name = os.Getenv("TRIM_RUN_USERNAME")
	}
	if name == "" {
		return 0, 0, "", fmt.Errorf("缺少 TRIM_USERNAME 环境变量，无法确定包用户")
	}

	u, err := user.Lookup(name)
	if err != nil {
		return 0, 0, "", fmt.Errorf("查找包用户 %s 失败: %w", name, err)
	}

	uid, err = strconv.Atoi(u.Uid)
	if err != nil {
		return 0, 0, "", fmt.Errorf("包用户 %s 的 uid 非法 (%s): %w", name, u.Uid, err)
	}

	gid, err = strconv.Atoi(u.Gid)
	if err != nil {
		return 0, 0, "", fmt.Errorf("包用户 %s 的 gid 非法 (%s): %w", name, u.Gid, err)
	}

	return uid, gid, name, nil
}

// chownAppDirs 把包运行目录属主修正为包用户。
// 应用目录（TRIM_APPDEST）只改目录本身：包用户需要在该目录创建 app.sock
// （统一网关监听），但不动其中的二进制文件。
func chownAppDirs(uid, gid int) error {
	for _, dir := range []string{os.Getenv("TRIM_PKGVAR"), os.Getenv("TRIM_PKGETC")} {
		if dir == "" {
			continue
		}

		if err := chownTree(dir, uid, gid); err != nil {
			return fmt.Errorf("%s: %w", dir, err)
		}
	}

	if appDest := os.Getenv("TRIM_APPDEST"); appDest != "" {
		if err := chownDir(appDest, uid, gid); err != nil {
			return fmt.Errorf("%s: %w", appDest, err)
		}
	}

	return nil
}

// chownDir 把目录本身（不含内容）属主修正为包用户。
func chownDir(dir string, uid, gid int) error {
	r, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}

	defer r.Close()

	return r.Chown(".", uid, gid)
}

// chownTree 递归 chown 目录内容：包目录内容有限（配置/数据库/日志），直接遍历即可。
// 用 os.Root 把所有操作限定在目录内（gosec G122 建议）：Root 会拒绝解析逃逸出
// 目录的符号链接，fs.WalkDir 也不跟随符号链接，避免 TOCTOU 路径穿越。
func chownTree(dir string, uid, gid int) error {
	r, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}

	defer r.Close()

	return fs.WalkDir(r.FS(), ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		return r.Chown(path, uid, gid)
	})
}

// dropProcess 依次清空附加组 → setgid → setuid，顺序不可调换
// （setuid 之后无法再 setgid/setgroups）。完成后校验实际身份。
func dropProcess(uid, gid int) error {
	if err := syscall.Setgroups([]int{gid}); err != nil {
		return fmt.Errorf("设置附加组失败: %w", err)
	}

	if err := syscall.Setgid(gid); err != nil {
		return fmt.Errorf("setgid(%d) 失败: %w", gid, err)
	}

	if err := syscall.Setuid(uid); err != nil {
		return fmt.Errorf("setuid(%d) 失败: %w", uid, err)
	}

	if os.Geteuid() != uid || os.Getegid() != gid {
		return fmt.Errorf("降权后身份校验失败: euid=%d egid=%d", os.Geteuid(), os.Getegid())
	}

	return nil
}
