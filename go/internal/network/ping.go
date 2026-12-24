// Copyright (c) 2026 Di1r1 — https://github.com/Di1r1/entware-manager
package network

import (
	"encoding/json"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"

	"entware-manager/internal/auth"
	"entware-manager/internal/cgiutil"
)

// pingTimeRe — строки вида «time=12.8 ms» из вывода busybox ping.
var pingTimeRe = regexp.MustCompile(`time=([0-9.]+) ms`)

// pingRttRe — iputils-фолбэк: «rtt min/avg/max/mdev = 0.027/0.027/0.027/0.000».
var pingRttRe = regexp.MustCompile(`rtt [^=]+= ([0-9.]+)/([0-9.]+)`)

// pingTarget — результат одного замера по маяку.
type pingTarget struct {
	Host string  `json:"host"`
	Ms   float64 `json:"ms"`
	Ok   bool    `json:"ok"`
}

// pingStats — счётчик потери пинга за сутки (день сбрасывает счётчик ФМК).
// Хранится в tmpfs (теряется на перезагрузке — это честно: «за сутки» = за uptime).
type pingStats struct {
	Date   string `json:"date"`   // YYYY-MM-DD
	Total  int    `json:"total"`  // опросов (failed+ok)
	Failed int    `json:"failed"` // опросов с промахом любого маяка
}

// pingStatsFile — счёт确定的 файл (РАЗДЕЛЯТЬ c PidFile dir). Temp+mv RULES п.10.
var pingStatsFile = "/tmp/entware/pid/ping_stats.json"

// pingHostRe — маркер допустимых хостов для exec (config — доверенный источник,
// но валидация заставляет быть CTF-safe: буквы/цифры/точка/дефис/двоеточие).
var pingHostRe = regexp.MustCompile(`^[a-zA-Z0-9.\-:]{1,64}$`)

// readWatchdogPing — чтение маяков и таймаута из .watchdog конфига.
// Дефолты совпадают с network_watchdog.sh: 8.8.8.8 + 1.1.1.1, таймаут 5.
// Вложенный ping_host2 перекрывает дефолт (в т.ч. "" — второй маяк выключен,
// как в shell `[ -n "$PING_HOST2" ]`); null/не-строка → остаётся дефолт.
// Legacy-плоский ping_host2 применяется, только если вложенного ключа нет.
func readWatchdogPing(host1, host2 *string, timeout *int) {
	*host1, *host2, *timeout = "8.8.8.8", "1.1.1.1", 5
	src := ConfigFile
	if v := os.Getenv("EWM_NET_CONFIG"); v != "" {
		src = v // тестовая точка входа (локальные проверки; на роутере не задан)
	}
	data, err := os.ReadFile(src)
	if err != nil || !json.Valid(data) {
		return
	}
	var cfg map[string]interface{}
	if json.Unmarshal(data, &cfg) != nil {
		return
	}
	nested2 := false
	if wd, ok := cfg["watchdog"].(map[string]interface{}); ok {
		if v, ok := wd["ping_host"].(string); ok && v != "" {
			*host1 = v
		}
		if v, ok := wd["ping_host2"].(string); ok {
			*host2 = v
			nested2 = true
		}
	}
	if v, ok := cfg["ping_host2"].(string); ok && !nested2 {
		*host2 = v // legacy-плоский ключ (как в migrateFlatWatchdog)
	}
	if wd, ok := cfg["watchdog"].(map[string]interface{}); ok && wd["ping_timeout"] != nil {
		if f, ok := wd["ping_timeout"].(float64); ok && f >= 1 && f <= 10 {
			*timeout = int(f)
		}
	}
}

// doPing — один ping c1 -W<sec>; ms точность до 0.1.
func doPing(host string, timeout int, out *pingTarget) {
	out.Host = host
	out.Ms = -1
	out.Ok = false
	if host == "" || timeout <= 0 || timeout > 10 || !pingHostRe.MatchString(host) {
		return
	}
	res, err := exec.Command("ping", "-c", "1", "-W", strconv.Itoa(timeout), host).Output()
	if err != nil {
		return
	}
	if m := pingTimeRe.FindSubmatch(res); m != nil {
		if v, perr := strconv.ParseFloat(string(m[1]), 64); perr == nil {
			out.Ms = v
			out.Ok = true
		}
	}
	if out.Ok {
		return
	}
	// Фолбэк для «обычного» ping (iputils): rtt min/avg/max/mdev = a/b/c/… —
	// выходим средним (это среда восстановления; на роутере нет).
	if m := pingRttRe.FindSubmatch(res); m != nil {
		if v, perr := strconv.ParseFloat(string(m[1]), 64); perr == nil {
			out.Ms = v
			out.Ok = true
		}
	}
}

// readPingStats — чтение счётчика (отсутствие/битость = нулевой счётчик).
func readPingStats() pingStats {
	var s pingStats
	data, err := os.ReadFile(pingStatsFile)
	if err != nil {
		return s
	}
	json.Unmarshal(data, &s)
	return s
}

// bumpPingStats — атомарная запись счётчика (tmp+mv, RULES п.10):
// смена дня → сброс; any-failed = +1 failed, всегда +1 total.
func bumpPingStats(anyFailed bool) pingStats {
	s := readPingStats()
	today := time.Now().Format("2006-01-02")
	if s.Date != today {
		s = pingStats{Date: today}
	}
	s.Total++
	if anyFailed {
		s.Failed++
	}
	tmp := pingStatsFile + ".tmp"
	if data, err := json.Marshal(s); err == nil {
		if os.WriteFile(tmp, data, 0644) == nil {
			os.Rename(tmp, pingStatsFile)
		}
	}
	return s
}

// HandlePing — GET /entware-cgi/network_ping.cgi
// Опрашивает маяки из .watchdog (ping_host + ping_host2 — второй опционален),
// ТОЛЬКО пока жив демон network_watchdog (живость — по pid-файлу readPID/pidAlive):
// служба остановлена → {"targets":[],"running":false}, пинг не форкается
// (единая функция с индикатором в панели: нет демона — нет кружков).
func HandlePing() {
	// POST — опрос + счётчик за сутки (RULES G3: запись = POST, Origin-гейт).
	// GET — чистое чтение (без записи счётчика).
	if !cgiutil.IsGET() && !cgiutil.IsPOST() {
		cgiutil.NotAllowed()
		return
	}
	isCount := cgiutil.IsPOST()
	if isCount {
		if auth.IsCrossSiteOrigin() {
			cgiutil.WriteJSON(map[string]string{"status": "error", "message": auth.CrossSiteDeny})
			return
		}
		cgiutil.ReadPOSTBody() // тело обязательно даже пустое (G3, иначе lighttpd 411)
	}
	if pid := readPID(); pid <= 0 || !pidAlive(pid) {
		resp := map[string]interface{}{"targets": []pingTarget{}, "running": false, "ts": time.Now().Unix()}
		if isCount {
			// не-опрос (демон остановлен) — в счётчик НЕ пишем; статистику отдаём
			s := readPingStats()
			resp["stats"] = map[string]interface{}{"total": s.Total, "failed": s.Failed}
		}
		cgiutil.WriteJSON(resp)
		return
	}
	pingHost, pingHost2, timeout := "", "", 5
	readWatchdogPing(&pingHost, &pingHost2, &timeout)
	targets := make([]pingTarget, 0, 2)
	var t1 pingTarget
	doPing(pingHost, timeout, &t1)
	targets = append(targets, t1)
	anyFailed := !t1.Ok
	if strings.TrimSpace(pingHost2) != "" && pingHost2 != "null" {
		var t2 pingTarget
		doPing(pingHost2, timeout, &t2)
		targets = append(targets, t2)
		if !t2.Ok {
			anyFailed = true
		}
	}
	// anyFailed — «потеря» опроса: промах ЛЮБОГО маяка (панель уже рисует
	// кружок по каждому маяку отдельно; счётчик — про долю неуспешных опросов).
	resp := map[string]interface{}{"targets": targets, "running": true, "ts": time.Now().Unix(),
		"ok": !anyFailed}
	if isCount {
		s := bumpPingStats(anyFailed)
		resp["stats"] = map[string]interface{}{"total": s.Total, "failed": s.Failed}
	}
	cgiutil.WriteJSON(resp)
}
