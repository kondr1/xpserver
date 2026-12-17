package main

import "strings"

// texts holds everything the window says in one language.
type texts struct {
	Name         string // the language in itself
	Title        string
	Folder       string
	FolderHint   string
	Browse       string
	PickTitle    string
	Password     string
	PasswordHint string
	Clients      string
	ClientsHint  string
	Port         string
	AllowWrite   string
	Start        string
	Stop         string
	Stopped      string
	Running      string // address, port
	Error        string // message
	NoFolder     string
	BadPort      string
	BadIP        string // address
	LogStarted   string // port, addresses
	LogNotSaved  string // message
	DarkTheme    string
	Hide         string
	Open         string
	Quit         string
}

var languages = []string{"en", "ru", "uz"}

var translations = map[string]*texts{
	"en": {
		Name:         "English",
		Title:        "Server for X-plore",
		Folder:       "Folder",
		FolderHint:   "for example, D:\\Movies",
		Browse:       "Browse…",
		PickTitle:    "Which folder to share?",
		Password:     "Password",
		PasswordHint: "can be left empty",
		Clients:      "Allowed clients (IPs separated by commas)",
		ClientsHint:  "empty: everyone on the network",
		Port:         "Port",
		AllowWrite:   "Allow uploading, renaming and deleting",
		Start:        "Start",
		Stop:         "Stop",
		Stopped:      "Server is stopped",
		Running:      "Running: %s, port %d",
		Error:        "Error: %s",
		NoFolder:     "choose a folder",
		BadPort:      "the port must be a number from 1 to 65535",
		BadIP:        "%q is not an IP address",
		LogStarted:   "started, port %d, all addresses: %s",
		LogNotSaved:  "settings were not saved: %v",
		DarkTheme:    "Dark theme",
		Hide:         "Hide to tray",
		Open:         "Open",
		Quit:         "Quit",
	},
	"ru": {
		Name:         "Русский",
		Title:        "Сервер для X-plore",
		Folder:       "Папка",
		FolderHint:   "например, D:\\Фильмы",
		Browse:       "Выбрать…",
		PickTitle:    "Какую папку раздавать?",
		Password:     "Пароль",
		PasswordHint: "можно оставить пустым",
		Clients:      "Кого пускать (IP через запятую)",
		ClientsHint:  "пусто: всех в сети",
		Port:         "Порт",
		AllowWrite:   "Разрешить загрузку, переименование и удаление",
		Start:        "Запустить",
		Stop:         "Остановить",
		Stopped:      "Сервер остановлен",
		Running:      "Работает: %s, порт %d",
		Error:        "Ошибка: %s",
		NoFolder:     "укажи папку",
		BadPort:      "порт должен быть числом от 1 до 65535",
		BadIP:        "%q не похоже на IP-адрес",
		LogStarted:   "запущен, порт %d, все адреса: %s",
		LogNotSaved:  "настройки не сохранились: %v",
		DarkTheme:    "Тёмная тема",
		Hide:         "Свернуть в трей",
		Open:         "Открыть",
		Quit:         "Выйти",
	},
	"uz": {
		Name:         "Oʻzbekcha",
		Title:        "X-plore uchun server",
		Folder:       "Papka",
		FolderHint:   "masalan, D:\\Filmlar",
		Browse:       "Tanlash…",
		PickTitle:    "Qaysi papka ulashilsin?",
		Password:     "Parol",
		PasswordHint: "boʻsh qoldirish mumkin",
		Clients:      "Kimga ruxsat berilsin (IP, vergul bilan)",
		ClientsHint:  "boʻsh: tarmoqdagi hammaga",
		Port:         "Port",
		AllowWrite:   "Yuklash, nomini oʻzgartirish va oʻchirishga ruxsat berish",
		Start:        "Ishga tushirish",
		Stop:         "Toʻxtatish",
		Stopped:      "Server toʻxtatilgan",
		Running:      "Ishlamoqda: %s, port %d",
		Error:        "Xato: %s",
		NoFolder:     "papkani tanlang",
		BadPort:      "port 1 dan 65535 gacha boʻlgan son boʻlishi kerak",
		BadIP:        "%q IP manzilga oʻxshamaydi",
		LogStarted:   "ishga tushdi, port %d, barcha manzillar: %s",
		LogNotSaved:  "sozlamalar saqlanmadi: %v",
		DarkTheme:    "Qorongʻi mavzu",
		Hide:         "Treyga yashirish",
		Open:         "Ochish",
		Quit:         "Chiqish",
	},
}

// matchLanguage turns a system locale such as "uz-Latn-UZ" or "ru_RU.UTF-8"
// into a supported language, English by default.
func matchLanguage(locale string) string {
	l, _, _ := strings.Cut(strings.ReplaceAll(strings.ToLower(locale), "_", "-"), "-")
	if _, ok := translations[l]; ok {
		return l
	}
	return "en"
}
