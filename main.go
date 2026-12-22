package main

import (
	"aviamess/internal/httpapi"
	"aviamess/internal/repository"
	"aviamess/internal/service"
	_ "embed"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"
)

//go:embed docs/openapi.yaml
var openAPISpec []byte

const swaggerHTML = `
<!DOCTYPE html>
<html lang="ru">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <title>Авиасообщение — Swagger UI</title>

    <link rel="stylesheet"
          href="https://cdn.jsdelivr.net/npm/swagger-ui-dist@5/swagger-ui.css">
</head>
<body>
    <div id="swagger-ui"></div>

    <script src="https://cdn.jsdelivr.net/npm/swagger-ui-dist@5/swagger-ui-bundle.js"></script>

    <script>
        window.onload = function () {
            // Проверяем введённые данные без сохранённых браузером учётных данных.
            function verifyBasicAuth() {
                let attempt = 0;
                const wrapActions = {
                    showDefinitions: (next, system) => definitions => {
                        ++attempt;
                        system.errActions.clearBy(e => e.get('authId') !== 'basicAuth');
                        return next(definitions);
                    },
                    authorizeWithPersistOption: (next, system) => async data => {
                        const current = ++attempt;
                        const auth = data.basicAuth;
                        const {username = '', password = ''} = auth?.value || {};
                        const errors = system.errActions;
                        errors.clearBy(e => e.get('authId') !== 'basicAuth');
                        function reject(message) {
                            if (current === attempt) {
                                errors.newAuthErr({authId: 'basicAuth', source: 'auth', level: 'error', message});
                            }
                        }
                        const encoder = new TextEncoder();
                        const bytes = encoder.encode(password);
                        if (!username || username.includes(':') || !bytes.length || bytes.length > 72) {
                            return reject('Проверьте имя пользователя и пароль.');
                        }
                        // Swagger UI кодирует Basic через btoa. Передаём ему байты UTF-8.
                        const value = {
                            username: Array.from(encoder.encode(username), b => String.fromCharCode(b)).join(''),
                            password: String.fromCharCode(...bytes)
                        };
                        try {
                            const response = await fetch('/api/me', {
                                credentials: 'omit', cache: 'no-store', redirect: 'error',
                                headers: {Authorization: 'Basic ' + btoa(value.username + ':' + value.password)}
                            });
                            if (response.status === 401) return reject('Неверное имя пользователя или пароль.');
                            if (!response.ok || (await response.json()).username !== username) {
                                return reject('Сервер не подтвердил учётную запись.');
                            }
                        } catch {
                            return reject('Не удалось проверить вход. Проверьте доступность API.');
                        }
                        if (current === attempt) return next({basicAuth: {...auth, value}});
                    }
                };
                return {statePlugins: {auth: {wrapActions}}};
            }

            SwaggerUIBundle({
                plugins: [verifyBasicAuth],
                url: "/openapi.yaml",
                dom_id: "#swagger-ui",
                deepLinking: true,
                requestInterceptor: function(req) {
                    const url = new URL(req.url, location.href);
                    if (url.origin !== location.origin || !url.pathname.startsWith('/api/')) return req;
                    // Cookie нужна только для выдачи CSRF-токена и записи после входа.
                    const signedIn = req.headers.Authorization || req.headers.authorization;
                    const read = ['GET','HEAD'].includes((req.method || 'GET').toUpperCase());
                    if (!signedIn || (read && url.pathname !== '/api/csrf')) {
                        req.credentials = 'omit';
                    } else if (!read) {
                        const token = document.cookie.split('; ').find(x => x.startsWith('XSRF-TOKEN='));
                        if (token) req.headers['X-XSRF-TOKEN'] = token.substring(11);
                    }
                    return req;
                }
            });
        };
    </script>
</body>
</html>
`

func main() {
	dsn := os.Getenv("DB_URL")
	if dsn == "" {
		log.Fatal("Задайте DB_URL для подключения к PostgreSQL")
	}
	db, err := repository.Open(dsn)
	if err != nil {
		log.Fatalf("Не удалось подключиться к PostgreSQL: %v", err)
	}
	defer db.Close()
	log.Println("Подключение к PostgreSQL установлено")
	pilotID, err := strconv.Atoi(os.Getenv("PILOT_ID"))
	if err != nil || pilotID <= 0 {
		log.Fatal("Укажите положительный PILOT_ID")
	}
	auth, err := httpapi.NewSecurity(os.Getenv("ADMIN_PASSWORD"), os.Getenv("PILOT_PASSWORD"), pilotID)
	if err != nil {
		log.Fatal(err)
	}
	os.Unsetenv("ADMIN_PASSWORD")
	os.Unsetenv("PILOT_PASSWORD")
	pilotService := service.NewPilotService(repository.NewPilotRepository(db))

	var notifier service.CrewNotifier

	if os.Getenv("SMTP_ENABLED") == "true" {
		config := service.LoadEmailConfig()

		emailNotifier, err := service.NewEmailCrewNotifier(
			config,
			pilotService,
		)
		if err != nil {
			log.Fatalf("Ошибка настройки SMTP: %v", err)
		}

		notifier = emailNotifier
		log.Println("Уведомления по электронной почте включены")
	} else {
		notifier = service.NewLogCrewNotifier()
		log.Println("Уведомления записываются в журнал")
	}

	handler := httpapi.NewRouter(db, auth, notifier, openAPISpec, swaggerHTML)
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	srv := &http.Server{Addr: addr, Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second}
	log.Printf("Авиасообщение: %s", addr)
	log.Fatal(srv.ListenAndServe())
}
