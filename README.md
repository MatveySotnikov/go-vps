# Практическая работа №15: Деплой приложения на VPS. Настройка systemd

**Выполнил:** Сотников Матвей  
**Группа:** ЭФМО-01-25  

---

## Цель работы
Освоить публикацию backend-приложения на удалённом Linux-сервере, настроить его как системную службу systemd, обеспечить автозапуск, автоматический перезапуск при сбоях и удобную диагностику.

## Задачи
- Подключиться к удалённому серверу по SSH и подготовить окружение.
- Создать выделенного пользователя и каталоги для приложения.
- Вынести конфигурацию в отдельный env-файл.
- Собрать Linux-бинарник и загрузить его на сервер.
- Написать unit-файл systemd.
- Запустить сервис и включить автозапуск.
- Проверить доступность через `/health`.
- Провести процедуру обновления и отката.

---

## 1. Инфраструктура и окружение

**Среда выполнения:** VirtualBox с Astra Linux (основана на Debian).  
**Сетевой доступ:** Сетевой мост (Bridged Adapter), IP-адрес виртуальной машины — `192.168.1.72`.  
**Способ подключения:** SSH с хост-машины на IP виртуальной машины.  
**Пользователь на сервере:** `sotnikov` (административные команды через `sudo`).


<img width="958" height="191" alt="astra" src="https://github.com/user-attachments/assets/fc46772d-1e17-4042-a7c7-2278e2c56f3b" />


**Подключение через SSH:**

<img width="416" height="182" alt="image" src="https://github.com/user-attachments/assets/43c4c7f1-ac5d-4094-b9f1-1f3af446b307" />

---

## 2. Подготовка сервера

Все команды выполнялись внутри Astra Linux.

**Обновление пакетов:**
```bash
sudo apt update && sudo apt upgrade -y
```

**Создание системного пользователя для сервиса:**

`sudo useradd --system --no-create-home --shell /usr/sbin/nologin tasksuser`

Создание рабочих каталогов:

```bash
sudo mkdir -p /opt/tasks
sudo chown -R tasksuser:tasksuser /opt/tasks
sudo mkdir -p /etc/tasks
```

## 3. Конфигурационный файл

**Создан env-файл `/etc/tasks/tasks.env`:**

```text
TASKS_PORT=8082
AUTH_BASE_URL=http://127.0.0.1:8081
REDIS_ADDR=127.0.0.1:6379
LOG_LEVEL=info
```

**Установлены права:**

```
sudo chown root:root /etc/tasks/tasks.env
sudo chmod 600 /etc/tasks/tasks.env
```

## 4. Сборка и доставка бинарника

Локально (Windows PowerShell):

`$env:GOOS="linux"; $env:GOARCH="amd64"; go build -o bin/tasks ./cmd/tasks`

<img width="120" height="45" alt="image" src="https://github.com/user-attachments/assets/9363947a-7890-4aac-bee8-8b36a6eeafec" />

Передача файла:

<img width="529" height="199" alt="image" src="https://github.com/user-attachments/assets/913e0c89-c0b6-4586-a481-52d86bb22892" />

**Размещение в рабочей директории:**

```bash
sudo mv /tmp/tasks /opt/tasks/tasks
sudo chown tasksuser:tasksuser /opt/tasks/tasks
sudo chmod 755 /opt/tasks/tasks
```

## 5. Unit-файл systemd

Создан `/etc/systemd/system/tasks.service`:

```ini
[Unit]
Description=Tasks Service
After=network.target

[Service]
Type=simple
User=tasksuser
WorkingDirectory=/opt/tasks
EnvironmentFile=/etc/tasks/tasks.env
ExecStart=/opt/tasks/tasks
Restart=always
RestartSec=2
NoNewPrivileges=true
LimitNOFILE=65535

[Install]
WantedBy=multi-user.target
```

## 6. Запуск и проверка

**Применение и старт:**

```bash
sudo systemctl daemon-reload
sudo systemctl start tasks
sudo systemctl enable tasks
```

**Просмотр логов:**

```bash
sudo journalctl -u tasks -n 20 --no-pager
```

<img width="609" height="488" alt="image" src="https://github.com/user-attachments/assets/73554cc8-66bc-4824-98f1-bf06b1476061" />

**Проверка службы через `/health`:**

`curl http://192.168.1.72:8082/health`

<img width="1231" height="267" alt="image" src="https://github.com/user-attachments/assets/6f8d89e4-9806-4b19-8d1e-f81064d405f4" />

**Обновление:**

<img width="1236" height="283" alt="image" src="https://github.com/user-attachments/assets/a9fe21c5-729d-45a2-80ac-ba0f7f83907b" />

**Откат:**

<img width="1233" height="271" alt="image" src="https://github.com/user-attachments/assets/ff8206b7-38e3-4506-a253-0850ec59a55e" />

## 8. Выводы

В ходе работы сервис tasks успешно развёрнут на виртуальной машине Astra Linux с использованием systemd. Настроен автозапуск 
и автоматический перезапуск при сбоях. Конфигурация вынесена во внешний env-файл, что 
упрощает управление параметрами без перекомпиляции. Диагностика через journalctl показала полную прозрачность работы службы. 
Освоены процедуры обновления и отката. Полученные навыки полностью соответствуют требованиям к эксплуатации backend-приложений 
на Linux-серверах.

## КВ

**Чем VPS отличается от локального запуска?**

VPS — удалённый сервер, доступный по сети, обеспечивающий постоянную работу приложения. Локальный запуск используется только для разработки.


**Почему systemd важен для backend-сервиса?**

Он превращает приложение в управляемую службу с автозапуском, перезапуском при падении, логированием и простым управлением через systemctl.


**Почему нельзя запускать от root?**

Из соображений безопасности: ошибка или компрометация приложения не должны давать полный доступ к системе.


**Зачем выносить конфигурацию в отдельный файл?**

Позволяет менять параметры без перекомпиляции, не хранить секреты в коде и использовать один бинарник в разных окружениях.


**Как просмотреть логи сервиса?**

`sudo journalctl -u tasks` (последние записи) или `-f` (в реальном времени).


**Как остановить/запустить/перезапустить службу?**

`sudo systemctl stop/start/restart tasks`.


**Что делает Restart=always?**

Сервис будет автоматически перезапущен при любом аварийном завершении.


**Что такое RestartSec?**

Задержка в секундах перед повторным запуском после сбоя.


**Как выполнить обновление версии?**

Заменить бинарник после остановки сервиса и снова запустить. Старая версия сохраняется для возможного отката.


**Как откатить изменения, если новая версия не работает?**

Восстановить предыдущий бинарник из резервной копии и перезапустить службу.








