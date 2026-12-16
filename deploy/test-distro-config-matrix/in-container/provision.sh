#!/usr/bin/env bash
# Runs INSIDE a clean, disposable release container. Installs, from the
# release's own package repositories, every program whose configuration the
# matrix validates, without starting any service (policy-rc.d / no systemd).
# usage: provision.sh FAMILY
set -euo pipefail
LC_ALL=C
export LC_ALL
family=$1

case "$family" in
apt)
    export DEBIAN_FRONTEND=noninteractive
    printf '#!/bin/sh\nexit 101\n' >/usr/sbin/policy-rc.d
    chmod 0755 /usr/sbin/policy-rc.d
    printf 'postfix postfix/main_mailer_type select Internet Site\npostfix postfix/mailname string matrix.example.test\n' | debconf-set-selections
    # A distribution's mirrors are inconsistent for a short while when a
    # publication is being synchronised: an index names a package file that is
    # not there yet (404), or an index does not match its checksum. Seen twice
    # on 16 Dec 2026 (Ubuntu 22.04/24.04, then 26.04). That is the mirror's
    # state at that minute, not a finding about this repository, so the index
    # refresh and the install are tried again a few times, with a fresh index
    # each time, before the run is called failed. Nothing else is retried.
    apt_get_with_fresh_index() {
        local attempt
        for attempt in 1 2 3 4 5; do
            if apt-get update -qq -o APT::Update::Error-Mode=any >/var/log/matrix-index.log 2>&1 && "$@"; then
                return 0
            fi
            echo "provision: package index or download failed (attempt $attempt of 5)" >&2
            tail -5 /var/log/matrix-index.log >&2 || true
            [ "$attempt" -lt 5 ] && sleep 120
        done
        return 1
    }
    apt_get_with_fresh_index true
    # Validators and the programs the panel configures. Recommends are left
    # out so only the named packages and their dependencies are measured.
    packages=(
        nginx php-fpm php-cli
        postfix
        # OpenDKIM: the real milter the postfix cases connect to (D3).
        opendkim
        # miltertest: the opendkim case asks OpenDKIM which domain it signs
        # for (Debian and Ubuntu package it on its own, from OpenDKIM's source).
        miltertest
        dovecot-core dovecot-imapd dovecot-pop3d dovecot-lmtpd
        # Sieve: the out-of-office reply (cmd/agent/mail_autoresponder.go).
        dovecot-sieve
        bind9 bind9-utils
        pdns-server pdns-backend-sqlite3
        nftables systemd sudo openssh-server mariadb-server
        ca-certificates procps
        # openssl s_client only: the validators' TLS clients (v_nginx_tls_default,
        # the mail SNI cases). The panel itself never needs the openssl command.
        openssl
        # polkitd and a system bus: the lingering rule's check (S4 R2b,
        # v_polkit_rules). Ubuntu 22.04 packages no polkitd (0.105 there).
        polkitd dbus-daemon dbus
    )
    available=()
    for p in "${packages[@]}"; do
        if apt-cache show -- "$p" >/dev/null 2>&1; then available+=("$p"); else echo "provision: $p is not packaged on this release" >&2; fi
    done
    install_available() {
        apt-get install -y -qq --no-install-recommends "${available[@]}" >/var/log/matrix-provision.log 2>&1
    }
    apt_get_with_fresh_index install_available \
        || { tail -40 /var/log/matrix-provision.log >&2; exit 1; }
    ;;
pacman)
    pacman -Syu --noconfirm --needed nginx php php-fpm postfix opendkim dovecot pigeonhole bind powerdns nftables systemd sudo openssh mariadb diffutils openssl procps-ng polkit \
        >/var/log/matrix-provision.log 2>&1 || { tail -40 /var/log/matrix-provision.log >&2; exit 1; }
    ;;
*) echo "unknown family: $family" >&2; exit 2 ;;
esac
command -v systemd-analyze >/dev/null 2>&1 || echo "provision: systemd-analyze is unavailable" >&2
