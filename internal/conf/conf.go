package conf

// Bootstrap 应用配置
type Bootstrap struct {
	Server *Server `yaml:"server"`
	Data   *Data   `yaml:"data"`
}

// Server 服务器配置
type Server struct {
	HTTP *ServerConfig `yaml:"http"`
	GRPC *ServerConfig `yaml:"grpc"`
}

// ServerConfig 服务器具体配置
type ServerConfig struct {
	Addr    string `yaml:"addr"`
	Timeout string `yaml:"timeout"`
}

// Data 数据配置
type Data struct {
	Database *Database `yaml:"database"`
	Redis    *Redis    `yaml:"redis"`
}

// Database 数据库配置
type Database struct {
	Driver string `yaml:"driver"`
	Source string `yaml:"source"`
}

// Redis 配置
type Redis struct {
	Addr string `yaml:"addr"`
}
