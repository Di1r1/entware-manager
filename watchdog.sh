#!/bin/sh
# shellcheck disable=SC2034
# Copyright (c) 2026 Di1r1 — https://github.com/Di1r1/entware-manager
# ==============================================
# Entware Manager - демон защиты от зависших процессов
# Версия: 3.0 (единый интерфейс start/stop/restart/status/daemon)
# ==============================================

export PATH=/opt/sbin:/opt/bin:/sbin:/bin:/usr/sbin:/usr/bin

. /opt/web_entware/lib/common.sh

CONFIG="/opt/web_entware/monitor_config.json"
COUNTER_DIR="/tmp/entware/counters"
IGNORE_COUNTER_DIR="/tmp/entware/counters_ignore"
PIDFILE="/tmp/entware/pid/watchdog.pid"
LOG_FILE="/tmp/entware/logs/monitor.log"
LOAD_HIST_DIR="/tmp/entware/temp_history"
LOG_INTERVAL=30

read_config() {
    if [ -f "$CONFIG" ] && command -v jq >/dev/null 2>&1; then
        i=0
        while IFS= read -r _v; do
            i=$((i + 1))
            case "$i" in
                1) ENABLED=$_v ;;
                2) INTERVAL=$_v ;;
                4) INDIVIDUAL_CPU=$_v ;;
                5) INDIVIDUAL_TIME=$_v ;;
                6) IGNORE_PS=$_v ;;
                7) MAX_PROCESSES=$_v ;;
                8) IGNORE_LIST=$_v ;;
            esac
        done << EOF
$(jq -r '.enabled // true, (.interval // 30), (.individual.enabled // true), (.individual.threshold_cpu // 20), (.individual.threshold_time // 120), (.ignore_ps // true), (.max_processes // 200), (if (.ignore|type)=="array" then (.ignore|join("|")) else "lighttpd|cron|ttyd|watchdog|ps|top" end), (.autostart // false)' "$CONFIG")
EOF
        if [ "$IGNORE_PS" != "false" ]; then
            IGNORE_PS="true"
        fi
        case "$MAX_PROCESSES" in
            ''|*[!0-9]*) MAX_PROCESSES=200 ;;
            *) [ "$MAX_PROCESSES" -lt 1 ] && MAX_PROCESSES=200 ;;
        esac
    else
        ENABLED=true
        INTERVAL=30
        INDIVIDUAL_CPU=20
        INDIVIDUAL_TIME=120
        IGNORE_LIST="lighttpd|cron|ttyd|watchdog|ps|top"
        IGNORE_PS=true
        log_message "WARN" "[monitor] jq не найден, использую настройки по умолчанию"
    fi

    [ -z "$ENABLED" ] || [ "$ENABLED" = "null" ] && ENABLED=true
    [ -z "$INTERVAL" ] || [ "$INTERVAL" = "null" ] && INTERVAL=30
    [ -z "$INDIVIDUAL_CPU" ] || [ "$INDIVIDUAL_CPU" = "null" ] && INDIVIDUAL_CPU=20
    [ -z "$INDIVIDUAL_TIME" ] || [ "$INDIVIDUAL_TIME" = "null" ] && INDIVIDUAL_TIME=120
    [ -z "$IGNORE_LIST" ] || [ "$IGNORE_LIST" = "null" ] && IGNORE_LIST="lighttpd|cron|ttyd|watchdog|ps|top"
}

kill_process() {
    pid=$1
    log_message "INFO" "[monitor] Убиваю процесс $pid"
    kill -9 "$pid" 2>/dev/null
}

daemon_loop() {
    read_config
    CPU_DIR="/tmp/entware/cpu_times"
    mkdir -p "$COUNTER_DIR" "$IGNORE_COUNTER_DIR" "$CPU_DIR" "$LOAD_HIST_DIR" "$(dirname "$PIDFILE")" "$(dirname "$LOG_FILE")" 2>/dev/null

    log_message "INFO" "[monitor] Демон запущен (PID: $$), ENABLED=$ENABLED, INTERVAL=$INTERVAL, CPU_THRESHOLD=$INDIVIDUAL_CPU, TIME_THRESHOLD=$INDIVIDUAL_TIME, IGNORE_PS=$IGNORE_PS, MAX_PROCESSES=$MAX_PROCESSES"

    rm -rf "${COUNTER_DIR:?}"/* "${IGNORE_COUNTER_DIR:?}"/* "${CPU_DIR:?}"/*

    trap 'log_message "INFO" "[monitor] Демон остановлен"; rm -f "$PIDFILE"; rm -rf "$COUNTER_DIR" "$IGNORE_COUNTER_DIR" "$CPU_DIR"; exit 0' TERM
    trap 'read_config; log_message "INFO" "[monitor] Конфигурация перечитана (CPU=$INDIVIDUAL_CPU TIME=$INDIVIDUAL_TIME IGNORE_PS=$IGNORE_PS MAX_PROCESSES=$MAX_PROCESSES)"' HUP

    # Сохраняем начальные CPU тики (utime+stime из /proc/pid/stat)
    # Поля после ')' в stat: state ppid pgrp session tty_nr tpgid flags minflt cminflt majflt cmajflt utime stime
    for pid_dir in /proc/[0-9]*/; do
        pid="${pid_dir%/}"; pid="${pid##*/}"
        read -r line 2>/dev/null < "/proc/$pid/stat" || continue
        after="${line#*)}"
        set -- $after
        [ $# -lt 13 ] && continue
        shift 11
        echo $(($1 + $2)) > "$CPU_DIR/$pid" 2>/dev/null
    done

    while true; do
        # Знаменатель — ДЕЛЬТА суммарных тиков за интервал, а не абсолютный
        # счётчик с загрузки: иначе любой процесс даёт ~0% и порог не срабатывает.
        # Суммарные тики без форков (read+арифметика вместо awk):
        # user nice system idle iowait irq softirq steal guest.
        cpu_u=0; cpu_n=0; cpu_s=0; cpu_id=0; cpu_io=0; cpu_ir=0; cpu_sq=0; cpu_st=0; cpu_g=0
        read -r _ cpu_u cpu_n cpu_s cpu_id cpu_io cpu_ir cpu_sq cpu_st cpu_g _ < /proc/stat 2>/dev/null || true
        total_now=$((cpu_u + cpu_n + cpu_s + cpu_id + cpu_io + cpu_ir + cpu_sq + cpu_st + cpu_g))
        total_prev=$(cat "$CPU_DIR/total_prev" 2>/dev/null || echo 0)
        echo "$total_now" > "$CPU_DIR/total_prev" 2>/dev/null
        total_dt=$((total_now - total_prev))

        # --- История нагрузки CPU для спарклайна панели ---
        if [ -f "$CPU_DIR/idle_prev" ]; then
            idle_prev=$(cat "$CPU_DIR/idle_prev" 2>/dev/null || echo 0)
            id_dt=$((cpu_id - idle_prev))
            busy=$((total_dt - id_dt))
            [ "$busy" -lt 0 ] && busy=0
            if [ "$total_dt" -gt 0 ]; then
                pct=$((busy * 100 / total_dt))
            else
                pct=0
            fi
            [ "$pct" -gt 100 ] && pct=100
            [ "$pct" -lt 0 ] && pct=0
            echo "$(date '+%F %T')|${pct}" >> "$LOAD_HIST_DIR/load.$(date +%F)"
            find "$LOAD_HIST_DIR" -maxdepth 1 -name 'load.*' -mtime +30 -delete 2>/dev/null || true
        fi
        echo "$cpu_id" > "$CPU_DIR/idle_prev"

        for pid_dir in /proc/[0-9]*/; do
            pid="${pid_dir%/}"; pid="${pid##*/}"
            [ "$pid" = "$$" ] && continue

            read -r line 2>/dev/null < "/proc/$pid/stat" || continue

            comm="${line#*(}"
            comm="${comm%)*}"

            after="${line#*)}"
            set -- $after
            [ $# -lt 13 ] && continue
            shift 11
            utime=$1
            stime=$2

            current=$((utime + stime))
            # prev через встроенный read (без форка cat); мусор — как свежий процесс.
            prev=$current
            if read -r _prev < "$CPU_DIR/$pid" 2>/dev/null; then
                case "$_prev" in ''|*[!0-9]*) ;; *) prev=$_prev ;; esac
            fi
            delta=$((current - prev))
            echo "$current" > "$CPU_DIR/$pid" 2>/dev/null

            if [ "$total_dt" -gt 0 ]; then
                cpu=$((delta * 100 / total_dt))
            else
                cpu=0
            fi

            if [ "$cpu" -lt "$INDIVIDUAL_CPU" ]; then
                # rm только если файлы есть: иначе 2 форка на процесс впустую.
                [ -f "$COUNTER_DIR/indiv_$pid" ] && rm -f "$COUNTER_DIR/indiv_$pid" 2>/dev/null
                [ -f "$IGNORE_COUNTER_DIR/indiv_$pid" ] && rm -f "$IGNORE_COUNTER_DIR/indiv_$pid" 2>/dev/null
                continue
            fi

            if [ "$IGNORE_PS" = "true" ]; then
                _cmd_base="${comm##*/}"
                case "$_cmd_base" in
                    ps|top) continue ;;
                esac
            fi

            is_ignore=0
            echo "$comm" | grep -qE "$IGNORE_LIST" && is_ignore=1

            if [ "$is_ignore" -eq 1 ]; then
                dir="$IGNORE_COUNTER_DIR"
                type="ИГНОРИРУЕМЫЙ"
            else
                dir="$COUNTER_DIR"
                type="ОБЫЧНЫЙ"
            fi

            counter_file="$dir/indiv_$pid"
            count=$INTERVAL
            if read -r _count < "$counter_file" 2>/dev/null; then
                case "$_count" in ''|*[!0-9]*) ;; *) count=$((_count + INTERVAL)) ;; esac
            fi
            echo "$count" > "$counter_file"

            if [ $((count % LOG_INTERVAL)) -eq 0 ] && [ "$count" -lt "$INDIVIDUAL_TIME" ]; then
                log_message "WARN" "[monitor] $type процесс $pid ($comm) CPU $cpu% держится уже $count сек"
            fi

            if [ "$count" -ge "$INDIVIDUAL_TIME" ]; then
                if [ "$is_ignore" -eq 1 ]; then
                    log_message "WARN" "[monitor] ИГНОРИРУЕМЫЙ процесс $pid ($comm) CPU $cpu% держится уже $INDIVIDUAL_TIME сек (не убит)"
                    rm -f "$counter_file"
                else
                    log_message "ERROR" "[monitor] Превышен порог: процесс $pid ($comm) CPU $cpu% в течение $INDIVIDUAL_TIME сек"
                    kill_process "$pid"
                    rm -f "$counter_file"
                fi
            fi
        done

        if [ -f "$LOG_FILE" ]; then
            size=$(wc -c < "$LOG_FILE" 2>/dev/null)
            if [ -n "$size" ] && [ "$size" -gt 1048576 ]; then
                mv "$LOG_FILE" "${LOG_FILE}.old"
                touch "$LOG_FILE"
                log_message "INFO" "[monitor] Лог ротирован"
            fi
        fi

        sleep "$INTERVAL"
    done
}

case "$1" in
    start)
        read_config
        [ "$ENABLED" = "true" ] || { echo "Disabled in config"; exit 1; }
        daemon_start "monitor" "$PIDFILE" "$LOG_FILE" "(^|[/ ])watchdog\.sh daemon"
        ;;
    stop)
        pid=$(cat "$PIDFILE" 2>/dev/null || true)
        daemon_stop "$PIDFILE" "(^|[/ ])watchdog\.sh daemon" 'rm -rf "$COUNTER_DIR"/* "$IGNORE_COUNTER_DIR"/*'
        log_message "INFO" "[monitor] Демон защиты остановлен (PID: ${pid:-?})"
        echo "Stopped"
        ;;
    restart)
        "$0" stop
        sleep 1
        "$0" start
        ;;
    status)
        daemon_status "$PIDFILE" "(^|[/ ])watchdog\.sh daemon"
        ;;
    daemon)
        daemon_loop
        ;;
    *)
        echo "Usage: $0 {start|stop|restart|status|daemon}"
        exit 1
        ;;
esac
