# code_execute seccomp

`code-execute.json` 钉住 [moby v27.3.1 default](https://github.com/moby/moby/blob/v27.3.1/profiles/seccomp/default.json)，避免各宿主机 Docker 默认 profile 漂移。

- 默认：`CODE_EXECUTE_BACKEND=docker` 且文件存在时自动挂载
- 覆盖：`CODE_EXECUTE_SECCOMP_PROFILE=/path/to.json`
- 关闭：`CODE_EXECUTE_SECCOMP_PROFILE=off`（回退到 daemon 默认）
