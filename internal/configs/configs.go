package configs

type PostgresParams struct {
	Host     string
	Port     string
	User     string
	Password string
	Database string
	SSLMode  string
}

type AppParams struct {
	ServerURL  string
	ServerName string
	PortRun    string
	GinMode    string
}

// AuthParams — проверка access-токенов ActiveOne (auth-service).
// Сами значения читает библиотека github.com/Nonameipal/AO из окружения,
// здесь они нужны, чтобы упасть при старте, если адрес JWKS не задан.
type AuthParams struct {
	JWKSURL string
}

// ActiveOneParams — обращения к ActiveOne от имени сервиса (поиск сотрудников).
type ActiveOneParams struct {
	BaseURL    string
	ServiceKey string
}

// UploadParams — файлы материалов Welcome и тренингов.
type UploadParams struct {
	Dir            string
	MaxFileSizeMB  int64 // документы и картинки
	MaxVideoSizeMB int64
}

type Configs struct {
	AppParams       AppParams
	PostgresParams  PostgresParams
	AuthParams      AuthParams
	ActiveOneParams ActiveOneParams
	UploadParams    UploadParams
}
