package model

// URLComponents 包含解析后的URL要素
type HttpURLComponents struct {
	Scheme   string // 协议 (http, https)
	Domain   string // 域名
	Port     int    // 端口
	Path     string // 路径
	Query    string // 查询参数
	Fragment string // 片段标识
	IsHTTPS  bool   // 是否HTTPS
}
