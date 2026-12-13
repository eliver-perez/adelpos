#!/usr/bin/env python3
"""Etapa N1, Fase F: un AD-EL POS de prueba de verdad contra una nube local (ADEL POS Cloud).

Arranca el servidor Go compilado de este árbol en modo de pruebas (test_mode, una base adel_pos_test_* de un clúster
aislado, su identidad y licencias de prueba de license-test) y lo hace hablar con una nube local por sus rutas cloud/* y
su trabajo de envío. Recorre los escenarios de la especificación §9 (contra la nube local) y comprueba lo que recibió la
nube con su base y su orden «admin».

La nube local es la de las pruebas (un clon de ADEL POS Cloud con su propio clúster): una carpeta con «nube.sh»
(iniciar, detener, api-iniciar, api-detener, lenta, cortar, colgar, normal, admin, url) y su registro
«registros/api.log». Nunca se usan la nube ni el servidor de licencias reales: la dirección de la nube es siempre
http://127.0.0.1:<puerto> (el guion se niega a otra), el servidor de pruebas solo habla con loopback (test_mode) y su
servidor de licencias es un puerto de loopback donde nadie escucha.

Uso (todo en un directorio temporal; el servidor y su base se borran al terminar salvo --conservar):

    python3 scripts/nube-local-e2e.py --nube <carpeta de nube.sh> --trabajo <carpeta nueva> \
        --servidor <bin/ad-el-pos-server> --license-test <bin/license-test> [--pg-port 55499] [--pg-password …] \
        [--puerto 8730] [--escenarios vincular,dia,respaldo,historial,latencia,atraso,desvincular]

    Por omisión corren todos menos «latencia» (la venta medida alternando la red). «atraso» y «latencia» se miden mejor
    en un servidor nuevo: --escenarios vincular,atraso (con GODEBUG=gctrace=1 se informa también el montón de Go).

    Etapa N3: «automatica» (la conexión automática del contrato 1.1.0 por las rutas de Go, con otro servidor de prueba
    en --puerto + 2, ADEL_TEST_CLOUD_ADDRESS y ADEL_TEST_CLOUD_AUTO_REUSE; el simulador de la nube hace de la otra
    computadora) no corre por omisión: --escenarios automatica, sola o después de las demás. Necesita la nube local
    1.1.0 (con su panel, «reemplazo-aprobar» y «sim»). Desde la etapa N3.1, la 1.1.1: la consulta trae el branch_id, el
    destino se manda con él y la auditoría lo guarda.

    # La carga inicial con un paquete del sistema anterior (la frase de paso por la entrada estándar):
    python3 scripts/nube-local-e2e.py --nube … --trabajo … --pg-port 55497 --historial-paquete <x.adelmig> \
        --escenarios historial-paquete < frase.txt

Con datos reales del restaurante aplican las reglas de CLAUDE.md §0: la carpeta de trabajo, el clúster y todo lo que
salga del paquete viven fuera del repositorio, en una carpeta 0700, y se borran al terminar. Este guion solo imprime
conteos, tiempos, tamaños y cifras agregadas (por día o por año), y deja en <trabajo>/resumen.json lo mismo.

Prohibido (el guion se niega): PostgreSQL 55432 y 55710, Go en 8181 u 8443.
"""

import argparse
import base64
import datetime
import hashlib
import http.server
import json
import os
import re
import secrets
import shutil
import signal
import statistics
import subprocess
import sys
import threading
import time
import urllib.error
import urllib.request
import uuid
from decimal import ROUND_HALF_UP, Decimal
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
LICENSE_VECTORS = ROOT / "contracts/licencias/v1/fixtures/vectors.json"
RECORD_TYPES = ROOT / "contracts/nube/v1/schemas/record-types.json"
FORBIDDEN_PORTS = {55432, 55710, 8181, 8443}
CLIENT_HEADERS = {"X-Client-Version": "0.20.0", "X-Client-Kind": "desktop"}
# La versión del texto del aviso que acepta la pantalla antes de vincular (etapa N2, N2-D2): cloud/link la exige.
NOTICE_VERSION = "1"
# Etapa N3: el aviso versión 2, el que muestran los tres botones de la conexión automática (cloud/auto-link lo exige).
AUTO_NOTICE_VERSION = "2"


class Falla(Exception):
    """Una comprobación de la prueba no se cumplió."""


def log(message):
    print(time.strftime("%H:%M:%S"), message, flush=True)


def check(condition, message):
    if not condition:
        raise Falla(message)


def new_id():
    return str(uuid.uuid4())


def money(value):
    return Decimal(str(value if value not in (None, "") else "0"))


def cents(value):
    return money(value).quantize(Decimal("0.01"), rounding=ROUND_HALF_UP)


def percentile(values, fraction):
    ordered = sorted(values)
    if not ordered:
        return 0.0
    index = min(len(ordered) - 1, max(0, int(round(fraction * (len(ordered) - 1)))))
    return ordered[index]


def latency_summary(values):
    if not values:
        return {}
    return {
        "n": len(values),
        "mediana_ms": round(statistics.median(values), 1),
        "p95_ms": round(percentile(values, 0.95), 1),
        "max_ms": round(max(values), 1),
    }


# --- La nube local -------------------------------------------------------------------------------------------------


class Nube:
    """La nube local de pruebas, por su guion nube.sh y su base (solo lectura)."""

    def __init__(self, folder, pg_bin):
        self.folder = Path(folder).resolve()
        self.script = self.folder / "nube.sh"
        self.api_log = self.folder / "registros/api.log"
        self.pg_bin = Path(pg_bin)
        check(self.script.exists(), f"No está {self.script}")
        self._dsn = None
        self.address = "http://127.0.0.1:8720"
        check(re.fullmatch(r"http://127\.0\.0\.1:\d+", self.address), "La nube de las pruebas solo es de loopback")

    def run(self, *args, check_ok=True):
        result = subprocess.run([str(self.script), *args], capture_output=True, text=True, cwd=self.folder)
        if check_ok and result.returncode != 0:
            raise Falla(f"nube.sh {args[0]} falló: {result.stderr.strip()[-400:]}")
        return result.stdout

    def admin(self, *args):
        return self.run("admin", *args)

    def identifier(self, output):
        match = re.search(r"Identificador:\s*([0-9a-f-]{36})", output)
        check(match, "La nube no devolvió un identificador")
        return match.group(1)

    def dsn(self):
        if self._dsn is None:
            self._dsn = self.run("url", "owner").strip()
        return self._dsn

    def sql(self, query, *params):
        """Una consulta de solo lectura; devuelve los renglones como listas de texto."""
        command = [str(self.pg_bin / "psql"), "--no-psqlrc", "-X", "-q", "-At", "-F", "\t", "-v", "ON_ERROR_STOP=1"]
        for index, value in enumerate(params, 1):
            command += ["-v", f"p{index}={value}"]
        environment = dict(os.environ, PGOPTIONS="-c default_transaction_read_only=on")
        result = subprocess.run(command + [self.dsn()], input=query, capture_output=True, text=True, env=environment)
        if result.returncode != 0:
            raise Falla(f"Consulta a la nube: {result.stderr.strip()[-400:]}")
        return [line.split("\t") for line in result.stdout.splitlines() if line != ""]

    def scalar(self, query, *params):
        rows = self.sql(query, *params)
        return rows[0][0] if rows else None

    def mode(self, name, *args):
        """iniciar la API, detenerla o ponerla en un modo de red (lenta, cortar, colgar, normal)."""
        self.run(name, *args)

    def api_log_size(self):
        return self.api_log.stat().st_size if self.api_log.exists() else 0

    def api_requests(self, since, server_id=None):
        """Las peticiones del registro de la API desde una posición: (método, ruta, código, ms)."""
        with open(self.api_log, "rb") as source:
            source.seek(since)
            text = source.read().decode("utf-8", "replace")
        requests = []
        for line in text.splitlines():
            if "msg=petición" not in line:
                continue
            fields = dict(re.findall(r'(\w+)=("[^"]*"|\S+)', line))
            if server_id and fields.get("server_id", "").strip('"') != server_id:
                continue
            requests.append((fields.get("method"), fields.get("path"), fields.get("status"), fields.get("time"),
                             int(fields.get("ms") or 0)))
        return requests


# --- El AD-EL POS de prueba ------------------------------------------------------------------------------------------


class Pos:
    """Un servidor Go de AD-EL POS en test_mode, con su base en un clúster aislado."""

    def __init__(self, options, name, port=None):
        self.options = options
        self.binary = Path(options.servidor).resolve()
        self.license_tool = Path(options.license_test).resolve()
        self.folder = Path(options.trabajo) / name
        self.folder.mkdir(mode=0o700, parents=True, exist_ok=False)
        self.config = self.folder / "server.json"
        self.identity = self.folder / "identity"
        self.log_path = self.folder / "server.log"
        self.port = port or options.puerto
        self.url = f"http://127.0.0.1:{self.port}/api/v1"
        self.database = f"adel_pos_test_ff_{name}_{secrets.token_hex(3)}"
        self.process = None
        self.device_id = ""
        self.device_token = ""
        self.session = ""
        self.provisioning = ""
        self.server_id = ""
        # Etapa N3: variables de entorno de más para este servidor (solo las de test_mode de la conexión automática).
        self.extra_env = {}
        check(self.port not in FORBIDDEN_PORTS and options.pg_port not in FORBIDDEN_PORTS, "Puerto prohibido")

    # Base y configuración.

    def pg(self, tool, *args, database="postgres", input_text=None, capture=True):
        command = [str(Path(self.options.pg_bin) / tool), "-h", "127.0.0.1", "-p", str(self.options.pg_port),
                   "-U", "postgres", *args]
        if tool == "psql":
            command += ["-X", "-q", "-At", "-F", "\t", "-v", "ON_ERROR_STOP=1", "-d", database]
        result = subprocess.run(command, input=input_text, capture_output=capture, text=True)
        if result.returncode != 0:
            raise Falla(f"{tool} falló: {(result.stderr or '').strip()[-400:]}")
        return result.stdout

    def sql(self, query):
        """Consulta la base de prueba (es desechable; las lecturas de comparación no escriben)."""
        output = self.pg("psql", database=self.database, input_text=query)
        return [line.split("\t") for line in output.splitlines() if line != ""]

    def scalar(self, query):
        rows = self.sql(query)
        return rows[0][0] if rows else None

    def create(self):
        check(self.database.startswith("adel_pos_test_"), "La base debe ser de pruebas")
        self.pg("createdb", "--owner=adel_app", self.database)
        config = {
            "environment": "development",
            "installation_mode": "server-terminal",
            "listen_address": f"127.0.0.1:{self.port}",
            "allow_lan": False,
            "allowed_origins": [],
            "database": {
                "host": "127.0.0.1",
                "port": self.options.pg_port,
                "name": self.database,
                "user": "adel_app",
                "password": self.options.pg_password,
                "ssl_mode": "disable",
                "ssl_root_cert": "",
                "max_connections": 12,
            },
            "license_mode": "development",
            "test_mode": True,
            "backup_directory": str(self.folder / "backups"),
            "postgres_bin": str(Path(self.options.pg_bin).resolve()),
            # Un servidor de licencias de loopback donde nadie escucha: nunca el real.
            "license_server_url": f"https://127.0.0.1:{self.options.puerto_licencias}",
        }
        with open(self.config, "x", opener=lambda path, flags: os.open(path, flags, 0o600)) as output:
            json.dump(config, output)
        for command in ("migrate", "prepare-setup"):
            result = subprocess.run([str(self.binary), command, "--config", str(self.config)], capture_output=True,
                                    text=True, cwd=self.folder)
            check(result.returncode == 0, f"{command} falló: {result.stdout[-300:]} {result.stderr[-300:]}")
        self.provisioning = (self.folder / "provisioning-token").read_text().strip()

    def drop(self):
        self.stop()
        self.pg("dropdb", "--if-exists", "--force", self.database)

    # Proceso.

    def start(self):
        check(self.process is None, "El servidor ya corre")
        environment = dict(os.environ, ADEL_TEST_LICENSE_TRUST=str(LICENSE_VECTORS),
                           ADEL_TEST_CLOUD_INTERVAL=self.options.intervalo)
        environment.pop("ADEL_LICENSE_ALLOW_REMOTE", None)
        environment.pop("ADEL_CLOUD_ALLOW_REMOTE", None)
        environment.pop("ADEL_TEST_CLOUD_ADDRESS", None)
        environment.pop("ADEL_TEST_CLOUD_AUTO_REUSE", None)
        environment.update(self.extra_env)
        self.log_file = open(self.log_path, "a")
        self.process = subprocess.Popen([str(self.binary), "serve", "--config", str(self.config)], cwd=self.folder,
                                        env=environment, stdout=self.log_file, stderr=self.log_file)
        deadline = time.time() + 60
        while time.time() < deadline:
            check(self.process.poll() is None, "El servidor de prueba terminó al arrancar (ver server.log)")
            try:
                with urllib.request.urlopen(f"{self.url}/health/ready", timeout=2) as response:
                    if response.status == 200:
                        return
            except OSError:
                pass
            time.sleep(0.2)
        raise Falla("El servidor de prueba no quedó listo")

    def stop(self, kill=False):
        if self.process is None:
            return
        if self.process.poll() is None:
            self.process.send_signal(signal.SIGKILL if kill else signal.SIGTERM)
            try:
                self.process.wait(timeout=60)
            except subprocess.TimeoutExpired:
                self.process.kill()
                self.process.wait()
        self.process = None
        self.log_file.close()

    def rss_kib(self):
        if self.process is None:
            return 0
        result = subprocess.run(["ps", "-o", "rss=", "-p", str(self.process.pid)], capture_output=True, text=True)
        return int(result.stdout.strip() or 0)

    def log_events(self, name):
        events = []
        with open(self.log_path) as source:
            for line in source:
                if f'"msg":"{name}"' in line:
                    try:
                        events.append(json.loads(line))
                    except ValueError:
                        pass
        return events

    # API.

    def request(self, method, route, body=None, timeout=60):
        headers = dict(CLIENT_HEADERS)
        headers.update({"Content-Type": "application/json", "X-Provisioning-Token": self.provisioning,
                        "X-Device-ID": self.device_id, "X-Device-Token": self.device_token,
                        "Authorization": f"Bearer {self.session}"})
        data = None if body is None or method == "GET" else json.dumps(body).encode()
        request = urllib.request.Request(f"{self.url}/{route}", data=data, method=method, headers=headers)
        try:
            with urllib.request.urlopen(request, timeout=timeout) as response:
                status, raw = response.status, response.read()
        except urllib.error.HTTPError as error:
            status, raw = error.code, error.read()
        try:
            return status, json.loads(raw or b"null")
        except ValueError:
            return status, {"raw": len(raw)}

    def call(self, method, route, body=None, status=200, timeout=60):
        code, result = self.request(method, route, body, timeout)
        if code != status:
            error = result.get("error", {}) if isinstance(result, dict) else {}
            raise Falla(f"{method} {route}: esperado {status}, recibido {code} {error.get('code')} {error.get('message')}")
        return result

    def mutate(self, method, route, body=None):
        body = dict(body or {})
        body.setdefault("operation_id", new_id())
        return self.call(method, route, body)

    def setup(self, name, timezone):
        result = self.call("POST", "setup", {"name": name, "timezone": timezone, "currency": "MXN", "theme": "light",
                                             "terminal_name": "Caja de la prueba"})
        self.device_id, self.device_token = result["device_id"], result["device_token"]
        self.login()
        self.server_id = json.loads((self.identity / "identity.json").read_text())["server_id"]

    def login(self):
        self.session = self.call("POST", "auth/login", {"username": "admin", "password": "admin"})["session_token"]

    # Licencias de prueba (license-test, llaves de los vectores).

    def issue_license(self, filename, cloud=False, license_id=None, activation_id=None, revision=None):
        command = [str(self.license_tool), "issue", "--identity", str(self.identity), "--type", "subscription",
                   "--output", str(filename)]
        if cloud:
            command += ["--cloud", "plan"]
        if license_id:
            command += ["--license-id", license_id, "--activation-id", activation_id, "--revision", str(revision)]
        environment = dict(os.environ, ADEL_TEST_MODE="1", ADEL_TEST_LICENSE_TRUST=str(LICENSE_VECTORS))
        result = subprocess.run(command, capture_output=True, text=True, env=environment)
        check(result.returncode == 0, f"license-test issue falló: {result.stderr[-300:]}")
        payload = Path(filename).read_text().strip().split(".")[1]
        content = json.loads(base64.urlsafe_b64decode(payload + "=" * (-len(payload) % 4)))
        return content

    def import_license(self, filename):
        return self.call("POST", "license/import", {"license": Path(filename).read_text().strip()})

    # Envío a la nube.

    def cloud_status(self):
        return self.call("GET", "cloud/status", timeout=90)

    def outbox_rows(self):
        return int(self.scalar("SELECT count(*) FROM app.cloud_outbox"))

    def local_state(self):
        """El estado del envío leído de la base de prueba. Se consulta esto y no GET cloud/status en cada vuelta:
        esa ruta pregunta a la nube cada vez (desafío y estado firmados) y comparte con el envío el límite de
        desafíos por minuto de la nube (contrato 16.2); consultarla cada segundo frenaría la carga con rate_limited."""
        row = self.sql(
            "SELECT link_id IS NOT NULL, history_completed_at IS NOT NULL, history_sent_records, "
            "coalesce(history_total_records, 0), coalesce(pause_reason, ''), coalesce(stopped_code, ''), "
            "coalesce(last_error_code, ''), checkpoint_after_history, coalesce(live_stopped_code, '') || "
            "coalesce(history_stopped_code, ''), (SELECT count(*) FROM app.cloud_batches), "
            "(SELECT count(*) FROM app.cloud_outbox) FROM app.cloud_state")[0]
        return {"linked": row[0] == "t", "complete": row[1] == "t", "sent": int(row[2]), "total": int(row[3]),
                "pause": row[4], "stopped": row[5], "error": row[6], "checkpoint_pending": row[7] == "t",
                "stream_stopped": row[8], "batches": int(row[9]), "outbox": int(row[10])}

    def sync_lock_held(self):
        """El ciclo del envío tiene su candado de sesión 7820148312 (N1-D1)."""
        return int(self.scalar("SELECT count(*) FROM pg_locks WHERE locktype = 'advisory' AND granted AND "
                               "((classid::bigint << 32) | objid::bigint) = 7820148312")) > 0

    def wait_state(self, condition, timeout, label):
        deadline = time.time() + timeout
        state = None
        while time.time() < deadline:
            state = self.local_state()
            if condition(state):
                return state
            time.sleep(1)
        raise Falla(f"{label}: el envío no llegó al estado esperado: {state}")

    def wait_synced(self, timeout=600, label="", extra=None):
        """Espera a que el envío esté al día: carga inicial completa, sin lotes pendientes, la salida vacía y sin
        corte posterior pendiente, dos veces seguidas; al final, una sola consulta de GET cloud/status."""
        started = time.time()
        deadline = started + timeout
        quiet = 0
        state = None
        while time.time() < deadline:
            state = self.local_state()
            done = (state["linked"] and state["complete"] and not state["batches"] and not state["outbox"]
                    and not state["checkpoint_pending"] and not state["stopped"] and not state["stream_stopped"]
                    and (extra is None or extra()))
            quiet = quiet + 1 if done else 0
            if quiet >= 2:
                elapsed = time.time() - started
                status = self.call("GET", "cloud/status", timeout=90)
                check(status.get("state") == "up_to_date", f"{label}: el estado dice {status.get('state')}")
                return elapsed
            time.sleep(1)
        raise Falla(f"El envío no quedó al día {label}: {state}")


# --- Operación del restaurante por la API real ------------------------------------------------------------------------


class Restaurante:
    """Catálogo, mesas, turno y ventas por la API real del servidor de prueba."""

    def __init__(self, pos):
        self.pos = pos
        self.methods = {}
        self.tables = {}
        self.products = {}
        self.reasons = []
        self.shift_id = None

    def seed(self):
        pos = self.pos
        for method in pos.call("GET", "payments/methods"):
            if method.get("code"):
                self.methods[method["code"]] = method["id"]
        meals = pos.call("POST", "catalog/categories", {"name": "Platillos F", "active": True})
        drinks = pos.call("POST", "catalog/categories", {"name": "Bebidas F", "active": True})
        self.products["burger"] = pos.call("POST", "catalog/products", {
            "name": "Hamburguesa F", "active": True, "category_id": meals["id"], "code": "HAMB-F", "kind": "product",
            "base_price": "120", "variants": [{"name": "Doble", "code": "HAMB-F-D", "price": "150", "active": True}]})
        self.products["soda"] = pos.call("POST", "catalog/products", {
            "name": "Refresco F", "active": True, "category_id": drinks["id"], "code": "REFR-F", "kind": "product",
            "base_price": "35"})
        self.products["tacos"] = pos.call("POST", "catalog/products", {
            "name": "Tacos F", "active": True, "category_id": meals["id"], "code": "TACO-F", "kind": "product",
            "base_price": "85.50"})
        area = pos.mutate("POST", "restaurant/areas", {"name": "Salón F", "active": True})
        for index in range(1, 17):
            name = f"Mesa {index}"
            self.tables[name] = pos.mutate("POST", "restaurant/tables", {
                "area_id": area["id"], "name": name, "shape": "rectangle", "x": 10 + (index % 6) * 120,
                "y": 10 + (index // 6) * 90, "width": 100, "height": 72, "seats": 4, "active": True})
        self.reasons = pos.call("GET", "restaurant/cancel-reasons")

    def open_shift(self, opening="500"):
        shift = self.pos.mutate("POST", "payments/shifts", {"opening_float": opening})
        self.shift_id = (shift.get("shift") or shift)["id"]
        return self.shift_id

    def line(self, product, quantity=1, variant=False):
        item = {"id": new_id(), "product_id": self.products[product]["id"], "quantity": quantity}
        if variant:
            item["variant_id"] = self.products[product]["variants"][0]["id"]
        return item

    def account(self, name, table=None, lines=(), extra=None):
        """Abre una cuenta (en una mesa o para llevar), guarda su borrador y lo envía a cocina."""
        pos = self.pos
        body = {"name": name, "mode": "dine_in"}
        if table is None:
            body.update({"mode": "takeaway", "origin": "Ventanilla"})
        else:
            body["table_id"] = self.tables[table]["id"]
        body.update(extra or {})
        bill = pos.mutate("POST", "restaurant/accounts", body)
        account_id = bill["account"]["id"]
        route = f"restaurant/accounts/{account_id}"
        bill = pos.mutate("PUT", f"{route}/draft", {"revision": bill["account"]["revision"], "items": list(lines)})
        preview = pos.call("GET", f"{route}/preview")
        pos.mutate("POST", f"{route}/confirm", {"revision": bill["account"]["revision"],
                                                "expected_fingerprint": preview["fingerprint"]})
        return account_id

    def refresh(self, account_id):
        return self.pos.call("GET", f"restaurant/accounts/{account_id}")

    def finance(self, account_id):
        return self.pos.call("GET", f"payments/accounts/{account_id}")

    def active_line(self, account_id, product):
        for item in self.refresh(account_id)["lines"]:
            if item["state"] == "active" and item["request"]["product_id"] == self.products[product]["id"]:
                return item
        raise Falla("La cuenta no tiene esa partida activa")

    def pay(self, account_id, method="cash", mode="total", amount=None, tip=None, received=None):
        body = {"method_id": self.methods[method], "mode": mode,
                "expected_balance": self.finance(account_id)["balance"], "operation_id": new_id()}
        if amount is not None:
            body["amount"] = amount
        if tip is not None:
            body["tip"] = tip
        if received is not None:
            body["received"] = received
        return self.pos.call("POST", f"payments/accounts/{account_id}/payments", body)["payment"]

    def refund(self, account_id, payment, amount):
        self.pos.mutate("POST", f"payments/accounts/{account_id}/refunds", {
            "mode": "payment", "payment_id": payment["id"], "amount": amount, "method_id": self.methods["cash"],
            "reason": "Devolución de la prueba"})

    def discount(self, account_id, value):
        self.pos.mutate("POST", f"payments/accounts/{account_id}/discounts", {
            "scope": "account", "method": "amount", "value": value, "reason": "Ajuste de la prueba",
            "expected_balance": self.finance(account_id)["balance"]})

    def charge(self, account_id, amount):
        self.pos.mutate("POST", f"payments/accounts/{account_id}/charges", {
            "concept": "Servicio a domicilio", "amount": amount, "reason": "Cargo de la prueba",
            "expected_balance": self.finance(account_id)["balance"]})

    def cancel_units(self, account_id, product, quantity):
        line = self.active_line(account_id, product)
        self.pos.mutate("POST", f"restaurant/accounts/{account_id}/cancel", {
            "revision": self.refresh(account_id)["account"]["revision"], "version_id": line["version_id"],
            "quantity": quantity, "reason": "Cancelación de la prueba"})

    def reduce(self, account_id, product, quantity):
        line = self.active_line(account_id, product)
        request = dict(line["request"])
        request["quantity"] = quantity
        route = f"restaurant/accounts/{account_id}"
        body = {"revision": self.refresh(account_id)["account"]["revision"], "version_id": line["version_id"],
                "line": request, "reason": "El cliente pidió menos"}
        body["expected_fingerprint"] = self.pos.call("POST", f"{route}/edit-preview", body)["fingerprint"]
        self.pos.mutate("POST", f"{route}/edit", body)

    def cancel_account(self, account_id):
        self.pos.mutate("POST", f"restaurant/accounts/{account_id}/cancel-account", {
            "revision": self.refresh(account_id)["account"]["revision"], "reason_id": self.reasons[0]["id"],
            "description": "Cancelación de la prueba"})

    def join(self, start, *others):
        result = self.pos.mutate("POST", "restaurant/table-unions", {
            "start_table_id": self.tables[start]["id"], "table_ids": [self.tables[name]["id"] for name in others]})
        return result["union"]

    def timed_sale(self):
        """Una venta completa para llevar (abrir, enviar a cocina y cobrar en efectivo); devuelve sus milisegundos."""
        started = time.perf_counter()
        account_id = self.account("Venta medida", None, [self.line("soda", 1), self.line("tacos", 1)])
        self.pay(account_id, "cash", "total", received="200")
        return (time.perf_counter() - started) * 1000

    def partial_cut(self):
        return self.pos.mutate("POST", f"payments/shifts/{self.shift_id}/partial-cuts", {})

    def cash_income(self, amount):
        self.pos.mutate("POST", f"payments/shifts/{self.shift_id}/income",
                        {"type": "other", "amount": amount, "concept": "Ingreso de la prueba"})

    def cash_withdrawal(self, amount):
        self.pos.mutate("POST", f"payments/shifts/{self.shift_id}/withdrawals",
                        {"type": "admin_delivery", "amount": amount})

    def close_shift(self, counted="1000"):
        route = f"payments/shifts/{self.shift_id}"
        self.pos.mutate("POST", f"{route}/closing", {})
        closing = self.pos.call("GET", f"{route}/closing")
        self.pos.mutate("PUT", f"{route}/closing/count", {"revision": closing["count"]["revision"], "lines": [],
                                                         "extra_mxn": counted, "extra_note": "Conteo de la prueba",
                                                         "notes": ""})
        closing = self.pos.call("GET", f"{route}/closing")
        self.pos.mutate("POST", f"{route}/closing/confirm", {"count_revision": closing["count"]["revision"]})
        self.shift_id = None


# --- Comparaciones con la nube ----------------------------------------------------------------------------------------


def record_types():
    return {item["name"]: item for item in json.loads(RECORD_TYPES.read_text())["types"]}


def pos_ids(pos, record_type):
    """Los «id» del contrato de los renglones de una tabla en la base de prueba (sin lo que no viaja)."""
    columns = record_type["id"].get("columns")
    table = record_type["table"]
    if record_type["id"]["kind"] == "fixed":
        return {record_type["id"]["value"]} if int(pos.scalar(f"SELECT count(*) FROM app.{table}")) else set()
    expression = "concat_ws(':', " + ", ".join(f"{column}::text" for column in columns) + ")"
    where = ""
    if table == "users":
        where = "WHERE NOT support"
    elif table == "roles":
        where = "WHERE NOT reserved"
    return {row[0] for row in pos.sql(f"SELECT {expression} FROM app.{table} {where}")}


def compare_records(nube, pos, branch_id, legacy_ids=None):
    """Compara, tipo por tipo, los registros vigentes de la nube con los renglones de la base: ni perdidos ni de más."""
    cloud = {}
    for kind, record_id in nube.sql(
            "SELECT type, record_id FROM facts.records WHERE branch_id = :'p1'::uuid AND NOT deleted "
            "AND NOT missing_in_pos", branch_id):
        cloud.setdefault(kind, set()).add(record_id)
    counts = {}
    problems = []
    for name, record_type in record_types().items():
        if not record_type.get("table"):
            continue
        if name.startswith("legacy_") and name != "legacy_import_batches":
            if legacy_ids is None:
                continue
        expected = pos_ids(pos, record_type)
        received = cloud.get(name, set())
        counts[name] = len(received)
        if expected != received:
            problems.append(f"{name}: {len(expected - received)} faltan y {len(received - expected)} sobran "
                            f"({len(expected)} en el POS)")
    counts["unit_cancellation"] = len(cloud.get("unit_cancellation", set()))
    counts["ledger_checkpoint"] = len(cloud.get("ledger_checkpoint", set()))
    counts["open_accounts"] = len(cloud.get("open_accounts", set()))
    check(not problems, "La nube no tiene exactamente lo del POS: " + "; ".join(problems))
    return counts


def reception(nube, branch_id):
    """Cuarentena, columnas descartadas, cortes de control y alertas de la sucursal."""
    quarantine = int(nube.scalar("SELECT count(*) FROM facts.quarantine WHERE branch_id = :'p1'::uuid", branch_id))
    dropped_alerts, dropped_columns = nube.sql(
        "SELECT count(*), coalesce(sum((detail->>'count')::int),0) FROM ops.alerts "
        "WHERE type='excluded_columns_dropped'")[0]
    checkpoints = dict(nube.sql("SELECT result, count(*) FROM facts.checkpoints WHERE branch_id = :'p1'::uuid "
                                "GROUP BY 1", branch_id))
    tables = nube.sql("SELECT CASE WHEN t->>'batch_id' IS NULL THEN 'tablas' ELSE 'tablas_del_historial' END, "
                      "t->>'result', count(*) FROM facts.checkpoints c, jsonb_array_elements(c.detail->'tables') t "
                      "WHERE c.branch_id = :'p1'::uuid GROUP BY 1, 2", branch_id)
    alerts = dict(nube.sql("SELECT type, count(*) FROM ops.alerts WHERE branch_id = :'p1'::uuid OR branch_id IS NULL "
                           "GROUP BY 1", branch_id))
    batches = nube.sql(
        "SELECT x.stream, count(*), coalesce(sum(x.records_total),0), coalesce(sum(x.records_quarantined),0), "
        "coalesce(sum(length(x.raw)),0) FROM ingest.batches x WHERE x.branch_id = :'p1'::uuid GROUP BY 1", branch_id)
    return {
        "cuarentena": quarantine,
        "alertas_columnas_descartadas": int(dropped_alerts),
        "columnas_descartadas": int(dropped_columns),
        "cortes": {key: int(value) for key, value in checkpoints.items()},
        "cortes_por_tabla": {f"{kind} {result}": int(count) for kind, result, count in tables},
        "alertas": {key: int(value) for key, value in alerts.items()},
        "lotes": {row[0]: {"lotes": int(row[1]), "registros": int(row[2]), "cuarentena": int(row[3]),
                           "bytes_comprimidos": int(row[4])} for row in batches},
    }


def check_reception(result, pos=None):
    check(result["cuarentena"] == 0, f"Hay {result['cuarentena']} registros en cuarentena")
    check(result["columnas_descartadas"] == 0 and result["alertas_columnas_descartadas"] == 0,
          "La nube descartó columnas excluidas")
    check(not result["cortes"].get("mismatch"), f"Cortes de control que no cuadran: {result['cortes']}")
    check(not any(key.endswith(" mismatch") for key in result["cortes_por_tabla"]),
          f"Tablas de los cortes que no cuadran: {result['cortes_por_tabla']}")
    for name in ("control_mismatch", "record_quarantined", "record_changed_same_version", "batch_id_conflict",
                 "excluded_columns_dropped"):
        check(not result["alertas"].get(name), f"Alerta inesperada en la nube: {name}")
    if pos is not None:
        check(not pos.log_events("cloud_batch_records_rejected"), "El POS registró columnas descartadas o cuarentena")
        check(not pos.log_events("cloud_checkpoint_mismatch"), "El POS registró un corte que no cuadra")


def cloud_day(nube, branch_id, since, until):
    """Las cifras de la nube de un rango de instantes (como consultas/cifras.sql: no borrados y que siguen en el POS)."""
    base = ("FROM facts.records WHERE branch_id = :'p1'::uuid AND type = '{kind}' AND NOT deleted AND NOT missing_in_pos "
            "AND (data->>'{field}')::timestamptz >= :'p2'::timestamptz AND (data->>'{field}')::timestamptz < :'p3'::timestamptz")

    def one(select, kind, field):
        return nube.sql(f"SELECT {select} " + base.format(kind=kind, field=field), branch_id, since, until)[0]

    sales = one("count(*), coalesce(sum((data->>'net')::numeric),0), coalesce(sum((data->>'tax')::numeric),0), "
                "coalesce(sum((data->>'discount')::numeric),0), coalesce(sum((data->>'charge')::numeric),0)",
                "sales_recognitions", "recognized_at")
    payments = one("count(*), coalesce(sum((data->>'amount')::numeric),0), coalesce(sum((data->>'tip')::numeric),0)",
                   "payments", "created_at")
    by_method = nube.sql(
        "SELECT data->>'method_name', count(*), sum((data->>'amount')::numeric), sum((data->>'tip')::numeric) "
        + base.format(kind="payments", field="created_at") + " GROUP BY 1 ORDER BY 1", branch_id, since, until)
    refunds = one("count(*), coalesce(sum((data->>'amount')::numeric),0)", "payment_refunds", "created_at")
    closures = one("count(*), coalesce(sum((data->>'expected_mxn')::numeric),0), "
                   "coalesce(sum((data->>'counted_mxn')::numeric),0), coalesce(sum((data->>'difference_mxn')::numeric),0)",
                   "cash_shift_closures", "closed_at")
    reports = nube.sql("SELECT data->>'kind', count(*) " + base.format(kind="cash_shift_reports", field="created_at")
                       + " GROUP BY 1 ORDER BY 1", branch_id, since, until)
    accounts = one("count(*), coalesce(sum((data->>'cancelled_units')::numeric),0), "
                   "coalesce(sum((data->>'cancelled_amount')::numeric),0)", "account_cancellations", "created_at")
    units = nube.sql("SELECT data->>'event_kind', count(*), sum((data->>'total')::numeric) "
                     + base.format(kind="unit_cancellation", field="cancelled_at") + " GROUP BY 1 ORDER BY 1",
                     branch_id, since, until)
    return {
        "ventas": {"renglones": int(sales[0]), "neto": str(money(sales[1])), "iva": str(money(sales[2])),
                   "descuento": str(money(sales[3])), "cargo": str(money(sales[4]))},
        "cobros": {"cobros": int(payments[0]), "importe": str(money(payments[1])), "propina": str(money(payments[2])),
                   "por_forma": {row[0]: {"cobros": int(row[1]), "importe": str(money(row[2])),
                                          "propina": str(money(row[3]))} for row in by_method}},
        "devoluciones": {"devoluciones": int(refunds[0]), "importe": str(money(refunds[1]))},
        "cierres": {"cierres": int(closures[0]), "esperado_mxn": str(money(closures[1])),
                    "contado_mxn": str(money(closures[2])), "diferencia_mxn": str(money(closures[3]))},
        "cortes_de_caja": {row[0]: int(row[1]) for row in reports},
        "cuentas_canceladas": {"cuentas": int(accounts[0]), "unidades": str(money(accounts[1])),
                               "importe": str(money(accounts[2]))},
        "unidades_canceladas": {row[0]: {"unidades": int(row[1]), "total": str(money(row[2]))} for row in units},
    }


def report(pos, report_id, query):
    return pos.call("GET", f"reports/run/{report_id}?{query}&page_size=200", timeout=120)


def report_totals(pos, report_id, query):
    result = report(pos, report_id, query)
    return result.get("totals") or {}, result


def column_keys(result):
    return [column["key"] for column in result.get("columns", [])]


def pos_day(pos, query):
    """Las cifras de los reportes de AD-EL POS para el mismo periodo."""
    sales, sales_result = report_totals(pos, "sales.summary", query)
    payments_totals, payments_result = report_totals(pos, "payments.by_method", query)
    refunds, _ = report_totals(pos, "payments.refunds", query)
    tips, _ = report_totals(pos, "payments.tips", query)
    shifts = report(pos, "cash.shifts", query)
    cuts = report(pos, "cash.cuts", query)
    voided = report(pos, "sales.voided_accounts", query)
    cancelled = report(pos, "products.cancelled", query)
    changes = report(pos, "products.quantity_changes", query)
    period = sales_result["meta"]["period"]
    return {
        "periodo": {"from": period["from"], "until": period["until"]},
        "ventas": sales, "cobros": payments_totals, "cobros_renglones": payments_result.get("rows"),
        "devoluciones": refunds, "propinas": tips,
        "turnos": shifts.get("totals"), "turnos_renglones": shifts.get("rows"),
        "cortes": cuts.get("rows"), "cuentas_canceladas": voided.get("totals"),
        "cuentas_canceladas_renglones": voided.get("rows"),
        "productos_cancelados": cancelled.get("totals"), "modificaciones": changes.get("totals"),
        "columnas": {"ventas": column_keys(sales_result), "cobros": column_keys(payments_result),
                     "turnos": column_keys(shifts), "cortes": column_keys(cuts), "canceladas": column_keys(voided),
                     "productos_cancelados": column_keys(cancelled), "modificaciones": column_keys(changes)},
    }


# --- Un servidor de salud de «otro entorno» ---------------------------------------------------------------------------


class OtherEnvironment:
    """Una «nube» de loopback que responde /api/health con otro entorno y cuenta lo que recibe."""

    def __init__(self, environment="production"):
        received = self.received = []

        class Handler(http.server.BaseHTTPRequestHandler):
            def do_GET(self):
                received.append(("GET", self.path))
                body = json.dumps({"status": "ok", "environment": environment}).encode()
                self.send_response(200)
                self.send_header("Content-Type", "application/json")
                self.send_header("Content-Length", str(len(body)))
                self.end_headers()
                self.wfile.write(body)

            def do_POST(self):
                received.append(("POST", self.path))
                self.send_response(500)
                self.end_headers()

            def log_message(self, *args):
                pass

        self.server = http.server.ThreadingHTTPServer(("127.0.0.1", 0), Handler)
        self.address = f"http://127.0.0.1:{self.server.server_address[1]}"
        self.thread = threading.Thread(target=self.server.serve_forever, daemon=True)
        self.thread.start()

    def close(self):
        self.server.shutdown()
        self.server.server_close()


# --- Escenarios ---------------------------------------------------------------------------------------------------------


class Prueba:
    def __init__(self, options):
        self.options = options
        self.nube = Nube(options.nube, options.pg_bin)
        self.summary = {"escenarios": {}}
        self.pos = None
        self.shop = None
        self.branch_id = None
        self.account_id = None
        self.license = None

    def save(self):
        path = Path(self.options.trabajo) / "resumen.json"
        path.write_text(json.dumps(self.summary, indent=2, ensure_ascii=False, default=str))

    def note(self, scenario, key, value):
        self.summary["escenarios"].setdefault(scenario, {})[key] = value
        self.save()

    # Preparación: un POS nuevo, configurado, con la licencia sin «cloud» y el catálogo.

    def prepare(self, name, timezone="America/Monterrey", seed=True, cloud=False, port=None):
        """Un POS nuevo, configurado y activado con una licencia de prueba (sin la función cloud, salvo cloud=True)."""
        self.pos = Pos(self.options, name, port)
        self.pos.create()
        self.pos.start()
        self.pos.setup("Restaurante de la prueba N1", timezone)
        filename = self.pos.folder / ("con-cloud.lic" if cloud else "sin-cloud.lic")
        self.license = self.pos.issue_license(filename, cloud=cloud)
        self.pos.import_license(filename)
        self.shop = Restaurante(self.pos)
        if seed:
            self.shop.seed()
        log(f"POS de prueba listo: base {self.pos.database}, puerto {self.pos.port}")

    def new_branch(self, license_id, name):
        if self.account_id is None:
            self.account_id = self.nube.identifier(self.nube.admin("cuenta-crear", "--nombre", "Pruebas N1 Fase F",
                                                                   "--correo", "pruebas@example.com"))
        self.branch_id = self.nube.identifier(self.nube.admin("sucursal-crear", "--cuenta", self.account_id,
                                                              "--nombre", name, "--licencia", license_id))
        return self.branch_id

    def link_code(self):
        output = self.nube.admin("clave-generar", "--sucursal", self.branch_id)
        match = re.search(r"(CLD-[A-Z0-9]{4}-[A-Z0-9]{4}-[A-Z0-9]{4})", output)
        check(match, "La nube no dio una clave")
        return match.group(1)

    # Paso 1: vincular sin «cloud», otro entorno sin gastar la clave, y la licencia con «cloud» después.

    def scenario_link(self):
        pos = self.pos
        folder = pos.folder
        first = self.license
        self.new_branch(first["license_id"], "Sucursal de la prueba")
        code = self.link_code()
        other = OtherEnvironment("production")
        try:
            code_status, body = pos.request("POST", "cloud/link", {"address": other.address, "link_code": code,
                                                                   "notice_accepted": True, "notice_version": NOTICE_VERSION}, timeout=90)
        finally:
            other.close()
        error = body.get("error", {})
        check(code_status == 409 and error.get("code") == "CLOUD_OTHER_ENVIRONMENT",
              f"Otro entorno: se esperaba 409 CLOUD_OTHER_ENVIRONMENT y llegó {code_status} {error.get('code')}")
        check(other.received == [("GET", "/api/health")], f"La nube de otro entorno recibió {other.received}")
        status = pos.call("POST", "cloud/link", {"address": self.nube.address, "link_code": code,
                                                 "notice_accepted": True, "notice_version": NOTICE_VERSION}, timeout=180)
        check(status.get("linked"), "No quedó vinculada")
        # Etapa N2 (N2-D2): el aviso aceptado queda auditado con la versión de su texto.
        notice = pos.scalar("SELECT after_state->>'notice_version' FROM app.audit_events WHERE action='cloud.linked' "
                            "ORDER BY occurred_at DESC LIMIT 1")
        check(notice == NOTICE_VERSION, f"La auditoría de vincular no lleva la versión del aviso: {notice!r}")
        log("Vinculada con la misma clave después del rechazo por otro entorno (la clave no se gastó)")
        # Sin «cloud»: la carga inicial espera (cloud_inactive).
        pos.wait_state(lambda state: state["pause"] == "cloud_inactive", 120, "Sin la función cloud")
        paused = pos.cloud_status()
        check((paused.get("pause") or {}).get("reason") == "cloud_inactive", "El estado no dice cloud_inactive")
        accepted = len(pos.log_events("cloud_batch_accepted"))
        check(accepted == 0, "Se aceptó un lote sin la función cloud")
        self.note("vincular", "otro_entorno", {"codigo": error.get("code"), "peticiones_a_esa_direccion": len(other.received)})
        self.note("vincular", "sin_cloud", {"estado": paused.get("state"), "pausa": paused["pause"]["reason"],
                                            "cloud_activa": (paused.get("cloud") or {}).get("active")})
        # La revisión 2 con «cloud»: se entrega encolada y la carga inicial pasa.
        started = time.time()
        second = pos.issue_license(folder / "con-cloud.lic", cloud=True, license_id=first["license_id"],
                                   activation_id=first["activation_id"], revision=2)
        pos.import_license(folder / "con-cloud.lic")
        self.license = second
        elapsed = pos.wait_synced(timeout=300, label="después de entregar la licencia con cloud")
        delivered = pos.log_events("cloud_license_delivered")
        check(delivered and delivered[-1].get("cloud_active"), "La licencia con cloud no se entregó o sigue inactiva")
        revision = self.nube.scalar("SELECT max(revision) FROM core.licenses WHERE license_id = :'p1'::uuid",
                                    first["license_id"]) if self._has_license_revision() else None
        status = pos.cloud_status()
        # Etapa N2 (N2-D3): la nube comparó el corte posterior a la carga inicial y cuadró, y queda en el estado; cada
        # lote aceptado dice su cuarentena y sus columnas descartadas, en cero.
        checkpoint = status.get("checkpoint") or {}
        check(checkpoint.get("result") == "match", f"El corte posterior a la carga no quedó en match: {checkpoint}")
        accepted = pos.log_events("cloud_batch_accepted")
        check(accepted and all(event.get("quarantined") == 0 and event.get("excluded_columns_dropped") == 0
                               for event in accepted),
              "Un lote aceptado no dice cuarentena y columnas descartadas en cero")
        self.note("vincular", "con_cloud", {"segundos_hasta_al_dia": round(time.time() - started, 1),
                                            "espera_al_dia": round(elapsed, 1), "revision_en_la_nube": revision,
                                            "licencia_entregada": status["license"]["delivered"],
                                            "historial": status["history"], "corte": checkpoint.get("result"),
                                            "lotes_aceptados": len(accepted)})
        log(f"Licencia con cloud entregada y carga inicial completa en {time.time() - started:.1f} s")

    def _has_license_revision(self):
        return bool(self.nube.sql("SELECT 1 FROM information_schema.columns WHERE table_schema='core' AND "
                                  "table_name='licenses' AND column_name='revision'"))

    # Paso 2 y 3: un día de operación con la red cortada, lenta, colgada y caída, y un lote repetido.

    def day_operations(self, label):
        """Operación variada: mesas, para llevar, efectivo y tarjeta, propina, devolución, ajustes y cancelaciones."""
        shop = self.shop
        accounts = []
        a = shop.account(f"{label} mesa 1", "Mesa 1", [shop.line("burger", 2), shop.line("soda", 2)])
        shop.pay(a, "cash", "total", tip="20", received="500")
        accounts.append(a)
        b = shop.account(f"{label} mesa 2", "Mesa 2", [shop.line("burger", 1, variant=True), shop.line("tacos", 2)])
        shop.pay(b, "cash", "partial", amount="100")
        shop.pay(b, "debit", "total", tip="15")
        accounts.append(b)
        c = shop.account(f"{label} llevar", None, [shop.line("tacos", 3), shop.line("soda", 1)])
        payment = shop.pay(c, "cash", "total", received="300")
        shop.refund(c, payment, "20")
        accounts.append(c)
        d = shop.account(f"{label} ajustes", "Mesa 3", [shop.line("burger", 3)])
        shop.discount(d, "30")
        shop.charge(d, "15")
        shop.pay(d, "debit", "total", tip="10")
        accounts.append(d)
        return accounts

    def cancellations(self, label):
        shop = self.shop
        # item.cancelled
        e = shop.account(f"{label} cancela", "Mesa 4", [shop.line("soda", 3), shop.line("tacos", 1)])
        shop.cancel_units(e, "soda", 1)
        shop.pay(e, "cash", "total", received="500")
        # item.modified reduciendo
        f = shop.account(f"{label} modifica", "Mesa 5", [shop.line("burger", 4, variant=True)])
        shop.reduce(f, "burger", 1)
        shop.pay(f, "debit", "total")
        # account.cancelled en una unión
        g = shop.account(f"{label} unión", "Mesa 6", [shop.line("burger", 2), shop.line("soda", 2)])
        shop.join("Mesa 6", "Mesa 7")
        shop.cancel_account(g)
        return [e, f, g]

    def measure(self, count):
        values = []
        for _ in range(count):
            values.append(self.shop.timed_sale())
        return values

    def wait_paused(self, timeout=150):
        state = self.pos.wait_state(lambda state: state["pause"] or state["error"], timeout, "La nube caída")
        return {"pausa": state["pause"], "ultimo_error": state["error"], "lotes_pendientes": state["batches"]}

    def scenario_day(self):
        pos, shop, nube = self.pos, self.shop, self.nube
        sample = self.options.muestras
        shop.open_shift("500")
        self.day_operations("Mañana")
        latency = {"normal": self.measure(sample)}
        pos.wait_synced(label="con la nube normal")
        # Catálogo y configuración que cambian.
        soda = pos.call("GET", f"catalog/products/{shop.products['soda']['id']}")
        soda["base_price"] = "38"
        pos.call("PATCH", f"catalog/products/{soda['id']}", soda)
        # Configuración que cambia: el teléfono y el nombre del restaurante («establishment»).
        settings = pos.call("GET", "settings")
        changed = {key: settings.get(key) for key in ("name", "timezone", "currency", "phone", "email", "address",
                                                      "theme")}
        changed.update({"name": "Restaurante de la prueba N1 (cambiado)", "phone": "8100000001"})
        pos.call("PUT", "settings", changed)
        shop.cash_income("150")
        shop.cash_withdrawal("100")
        shop.partial_cut()
        # La nube caída (conexión rechazada) con ventas pendientes.
        nube.mode("api-detener")
        self.day_operations("Caída")
        latency["caida"] = self.measure(sample)
        down = self.wait_paused()
        status = pos.cloud_status()
        nube.mode("api-iniciar")
        resumed = pos.wait_synced(timeout=900, label="después de la nube caída")
        self.note("red", "caida", dict(down, estado=status.get("state"), pausa_estado=status.get("pause"),
                                       segundos_hasta_al_dia=round(resumed, 1)))
        log(f"Nube caída: retomó y quedó al día en {resumed:.1f} s")
        # Conexión cortada (connection reset) a media operación.
        nube.mode("cortar")
        self.cancellations("Corte")
        latency["cortada"] = self.measure(sample)
        self.wait_paused()
        nube.mode("normal")
        resumed = pos.wait_synced(timeout=900, label="después de cortar la conexión")
        self.note("red", "cortada", {"segundos_hasta_al_dia": round(resumed, 1)})
        # La nube lenta (3 s por bloque en cada sentido) mientras envía.
        nube.mode("lenta", "3s")
        self.day_operations("Lenta")
        latency["lenta"] = self.measure(sample)
        slow = pos.wait_synced(timeout=900, label="con la nube lenta")
        nube.mode("normal")
        self.note("red", "lenta", {"segundos_hasta_al_dia": round(slow, 1)})
        # La nube colgada (acepta y nunca responde).
        nube.mode("colgar")
        self.day_operations("Colgada")
        latency["colgada"] = self.measure(sample)
        time.sleep(5)
        nube.mode("normal")
        resumed = pos.wait_synced(timeout=900, label="después de la nube colgada")
        self.note("red", "colgada", {"segundos_hasta_al_dia": round(resumed, 1)})
        latency["normal_al_final"] = self.measure(sample)
        # El mismo lote dos veces: el POS se apaga de golpe justo después de que la nube aceptó un lote y antes de que
        # le llegue la respuesta (nube lenta); al arrancar lo reenvía idéntico y la nube responde duplicate.
        duplicate = self.duplicate_batch()
        self.note("red", "lote_repetido", duplicate)
        # El cierre del día.
        shop.close_shift("1500")
        pos.wait_synced(label="después del cierre")
        cloud_name = nube.scalar("SELECT data->>'name' FROM facts.records WHERE branch_id = :'p1'::uuid AND "
                                 "type = 'establishment'", self.branch_id)
        cloud_price = nube.scalar("SELECT data->>'base_price' FROM facts.records WHERE branch_id = :'p1'::uuid AND "
                                  "type = 'catalog_products' AND record_id = :'p2'", self.branch_id, soda["id"])
        check(cloud_name == "Restaurante de la prueba N1 (cambiado)", "La nube no tiene el nombre nuevo del restaurante")
        check(money(cloud_price) == Decimal("38"), "La nube no tiene el precio nuevo del producto")
        self.note("dia", "cambios_de_catalogo_y_configuracion", {"nombre": "igual", "precio": str(cloud_price)})
        self.note("red", "venta_ms", {name: latency_summary(values) for name, values in latency.items()})
        self.check_all("dia")
        self.compare_day("dia")

    def duplicate_batch(self):
        pos, nube, shop = self.pos, self.nube, self.shop
        pos.wait_synced(label="antes del lote repetido")
        nube.mode("lenta", "4s")
        mark = nube.api_log_size()
        accepted_before = len(pos.log_events("cloud_batch_accepted"))
        account_id = shop.account("Repetido", "Mesa 8", [shop.line("soda", 1)])
        shop.pay(account_id, "cash", "total", received="100")
        deadline = time.time() + 120
        killed = False
        while time.time() < deadline:
            requests = nube.api_requests(mark, pos.server_id)
            if any(method == "POST" and path == "/api/v1/batches" and code == "200" for method, path, code, _, _ in requests):
                pos.stop(kill=True)
                killed = True
                break
            time.sleep(0.05)
        check(killed, "La nube lenta no recibió el lote")
        check(len(pos.log_events("cloud_batch_accepted")) == accepted_before,
              "El POS alcanzó a recibir la respuesta antes de apagarse")
        nube.mode("normal")
        pos.start()
        pos.wait_synced(label="después del lote repetido")
        duplicates = [event for event in pos.log_events("cloud_batch_accepted") if event.get("duplicate")]
        check(duplicates, "El lote reenviado no llegó como duplicate")
        stored = nube.scalar("SELECT count(*) FROM ingest.batches WHERE branch_id = :'p1'::uuid AND stream = :'p2' "
                             "AND sequence = :'p3'", self.branch_id, duplicates[-1]["stream"], duplicates[-1]["sequence"])
        check(int(stored) == 1, "La nube guardó el lote repetido dos veces")
        log("Lote repetido: la nube respondió duplicate y no aplicó nada dos veces")
        return {"duplicados": len(duplicates), "aplicados_en_el_duplicado": duplicates[-1].get("applied")}

    def check_all(self, scenario, legacy=False):
        counts = compare_records(self.nube, self.pos, self.branch_id, legacy_ids=True if legacy else None)
        result = reception(self.nube, self.branch_id)
        check_reception(result, self.pos)
        self.note(scenario, "registros_por_tipo", counts)
        self.note(scenario, "recepcion", result)
        log(f"{scenario}: la nube tiene exactamente lo del POS ({sum(counts.values())} registros vigentes); "
            f"cuarentena {result['cuarentena']}, columnas descartadas {result['columnas_descartadas']}, "
            f"cortes {result['cortes']}")

    def compare_day(self, scenario, query="period=today"):
        pos_figures = pos_day(self.pos, query)
        period = pos_figures["periodo"]
        cloud = cloud_day(self.nube, self.branch_id, period["from"], period["until"])
        self.note(scenario, "cifras_pos", pos_figures)
        self.note(scenario, "cifras_nube", cloud)
        problems = compare_figures(pos_figures, cloud)
        self.note(scenario, "cifras_diferencias", problems)
        check(not problems, "Las cifras no cuadran: " + "; ".join(problems))
        log(f"{scenario}: las cifras del día cuadran (ventas, cobros, corte de caja y cancelaciones)")

    # Paso 4a: restaurar un respaldo (época nueva).

    def scenario_restore(self):
        pos, shop, nube = self.pos, self.shop, self.nube
        pos.wait_synced(label="antes del respaldo")
        backup = pos.folder / "respaldo.dump"
        pos.pg("pg_dump", "-Fc", "-f", str(backup), pos.database)
        epochs_before = int(nube.scalar("SELECT count(*) FROM ingest.epochs WHERE branch_id = :'p1'::uuid", self.branch_id))
        # Lo que se hace después del respaldo se pierde al restaurar.
        shop.open_shift("300")
        lost = [shop.account("Después del respaldo", "Mesa 9", [shop.line("tacos", 2)])]
        shop.pay(lost[0], "cash", "total", received="200")
        lost.append(shop.account("Después del respaldo 2", None, [shop.line("soda", 2)]))
        shop.pay(lost[1], "debit", "total")
        pos.wait_synced(label="con lo posterior al respaldo")
        pos.stop()
        pos.pg("dropdb", "--force", pos.database)
        pos.pg("createdb", "--owner=adel_app", pos.database)
        started = time.time()
        pos.pg("pg_restore", "--no-owner", "--role=adel_app", "-d", pos.database, str(backup))
        restored = time.time() - started
        pos.start()
        pos.login()
        elapsed = pos.wait_synced(timeout=900, label="después de restaurar")
        epochs = nube.sql("SELECT ordinal, history_complete FROM ingest.epochs WHERE branch_id = :'p1'::uuid ORDER BY 1",
                          self.branch_id)
        missing = int(nube.scalar("SELECT count(*) FROM facts.records WHERE branch_id = :'p1'::uuid AND missing_in_pos",
                                  self.branch_id))
        lost_missing = nube.scalar("SELECT count(*) FROM facts.records WHERE branch_id = :'p1'::uuid AND missing_in_pos "
                                   "AND type='restaurant_accounts' AND record_id IN (:'p2', :'p3')",
                                   self.branch_id, lost[0], lost[1])
        check(len(epochs) == epochs_before + 1, "Restaurar no empezó una época nueva en la nube")
        check(int(lost_missing) == 2, "Las cuentas posteriores al respaldo no quedaron como «ya no están en el POS»")
        alerts = dict(nube.sql("SELECT type, count(*) FROM ops.alerts WHERE branch_id = :'p1'::uuid AND type IN "
                               "('data_restored','records_missing_after_restore') GROUP BY 1", self.branch_id))
        self.note("respaldo", "resultado", {"epocas": len(epochs), "segundos_restaurar": round(restored, 1),
                                            "segundos_hasta_al_dia": round(elapsed, 1),
                                            "registros_ya_no_en_el_pos": missing, "alertas": alerts})
        log(f"Respaldo restaurado: época nueva, carga inicial otra vez en {elapsed:.1f} s; {missing} registros marcados")
        self.shop.shift_id = None
        self.check_all("respaldo")
        self.compare_day("respaldo")

    # Paso 4b: importar el historial con la sucursal vinculada (época nueva a propósito), cortando a media carga.

    def scenario_clean_history(self):
        """El historial se importa solo en una instalación limpia (sin operación ni catálogo propio, 9H): un segundo
        POS limpio, con la licencia con «cloud», se vincula a otra sucursal y después importa el historial sintético
        vinculado (época nueva a propósito), con la conexión cortada a media carga."""
        saved = (self.pos, self.shop, self.branch_id, self.license)
        try:
            self.prepare("limpio", self.options.zona, seed=False, cloud=True, port=self.options.puerto + 1)
            self.new_branch(self.license["license_id"], "Sucursal del historial sintético")
            self.pos.call("POST", "cloud/link", {"address": self.nube.address, "link_code": self.link_code(),
                                                 "notice_accepted": True, "notice_version": NOTICE_VERSION}, timeout=180)
            self.pos.wait_synced(label="la instalación limpia vinculada")
            self.scenario_history()
        finally:
            if not self.options.conservar:
                self.pos.drop()
            else:
                self.pos.stop()
            self.pos, self.shop, self.branch_id, self.license = saved

    def scenario_history(self, package=None, passphrase=None, cut=True, scenario="historial"):
        pos, nube = self.pos, self.nube
        if package is None:
            passphrase = "frase de la prueba sintetica " + secrets.token_hex(4)
            package = pos.folder / "sintetico.adelmig"
            environment = dict(os.environ, ADEL_TEST_MODE="1")
            result = subprocess.run([str(pos.binary), "legacy-synthetic", "--output", str(package)],
                                    input=passphrase + "\n", capture_output=True, text=True, env=environment)
            check(result.returncode == 0, f"legacy-synthetic falló: {result.stdout[-300:]}")
        epochs_before = int(nube.scalar("SELECT count(*) FROM ingest.epochs WHERE branch_id = :'p1'::uuid",
                                        self.branch_id)) if self.branch_id else 0
        timings = import_package(pos, Path(package), passphrase)
        self.note(scenario, "importacion", timings)
        log(f"Historial importado en {timings['segundos_importar']:.1f} s")
        if self.branch_id is None:
            return
        started = time.time()
        if cut:
            nube.mode("lenta", "1s")
            mark = nube.api_log_size()
            deadline = time.time() + 300
            while time.time() < deadline:
                sent = [1 for method, path, code, _, _ in nube.api_requests(mark, pos.server_id)
                        if method == "POST" and path == "/api/v1/batches" and code == "200"]
                if len(sent) >= 2:
                    break
                time.sleep(0.2)
            nube.mode("api-detener")
            state = pos.local_state()
            check(not state["complete"], "La carga inicial terminó antes de cortar la conexión")
            cut_at = {"enviados": state["sent"], "total": state["total"], "lotes_pendientes": state["batches"]}
            time.sleep(40)
            nube.mode("api-iniciar")
            self.note(scenario, "corte_a_media_carga", {"historial_al_cortar": cut_at})
        elapsed = pos.wait_synced(timeout=3600, label="después de importar el historial")
        epochs = int(nube.scalar("SELECT count(*) FROM ingest.epochs WHERE branch_id = :'p1'::uuid", self.branch_id))
        check(epochs == epochs_before + 1, "Importar el historial no empezó una época nueva")
        self.note(scenario, "carga", {"segundos_hasta_al_dia": round(time.time() - started, 1),
                                      "espera": round(elapsed, 1), "epocas": epochs})
        self.check_all(scenario, legacy=True)
        self.compare_legacy(scenario)

    def compare_legacy(self, scenario):
        figures = legacy_by_year(self.nube, self.branch_id)
        reports = legacy_reports_by_year(self.pos, sorted(figures["ventas"].keys()))
        self.note(scenario, "historial_por_anio_nube", figures)
        self.note(scenario, "historial_por_anio_pos", reports)
        # La nube guarda los importes del historial a la escala de su columna (el IVA del anterior trae 4 decimales); el
        # reporte de AD-EL POS suma igual y muestra centavos: se comparan redondeados a centavos.
        problems = []
        for year, values in figures["ventas"].items():
            pos_values = reports.get(year, {})
            for label, cloud_key, pos_key in (("neto", "neto", "neto"), ("IVA", "iva", "iva")):
                if cents(values[cloud_key]) != cents(pos_values.get(pos_key)):
                    problems.append(f"{year}: {label} nube {values[cloud_key]} POS {pos_values.get(pos_key)}")
        for year, values in figures["pagos"].items():
            pos_values = reports.get(year, {})
            if cents(values["importe"]) != cents(pos_values.get("cobrado")):
                problems.append(f"{year}: pagos nube {values['importe']} POS {pos_values.get('cobrado')}")
        self.note(scenario, "historial_diferencias", problems)
        check(not problems, "El historial por año no cuadra: " + "; ".join(problems))
        log(f"{scenario}: el historial por año cuadra ({len(figures['ventas'])} años)")

    def cut_during_load(self, percent, seconds=40):
        """Detiene la nube cuando la carga inicial va en «percent» por ciento y la vuelve a iniciar «seconds» después;
        devuelve cuándo retomó el envío (el primer lote aceptado después) y los segundos perdidos."""
        pos, nube = self.pos, self.nube
        deadline = time.time() + 7200
        state = pos.wait_state(lambda state: state["complete"] or (state["total"] and
                                                                  state["sent"] * 100 >= percent * state["total"]),
                               7200, "La carga inicial")
        check(not state["complete"], "La carga inicial terminó antes de cortar la conexión")
        accepted = len(pos.log_events("cloud_batch_accepted"))
        cut_at = time.time()
        nube.mode("api-detener")
        state = pos.local_state()
        at_cut = {"enviados": state["sent"], "total": state["total"],
                  "percent": int(state["sent"] * 100 / state["total"])}
        time.sleep(seconds)
        nube.mode("api-iniciar")
        back = time.time()
        while time.time() < deadline and len(pos.log_events("cloud_batch_accepted")) <= accepted + 1:
            time.sleep(0.5)
        resumed = time.time()
        log(f"Carga cortada en {at_cut['percent']} %: la nube volvió a los {seconds} s y el envío retomó "
            f"{resumed - back:.1f} s después")
        return {"historial_al_cortar": at_cut, "segundos_nube_caida": round(back - cut_at, 1),
                "segundos_hasta_retomar": round(resumed - back, 1), "segundos_perdidos": round(resumed - cut_at, 1)}

    # Paso 8: un atraso largo con la nube caída.

    def scenario_backlog(self):
        pos, shop, nube = self.pos, self.shop, self.nube
        pos.wait_synced(label="antes del atraso")
        if shop.shift_id is None:
            shop.open_shift("1000")
        nube.mode("api-detener")
        started = time.time()
        accounts = self.options.atraso_cuentas
        errors = []

        def worker(index, total):
            try:
                for number in range(index, accounts, total):
                    lines = [shop.line("tacos", 1 + number % 3), shop.line("soda", 1 + number % 2)]
                    if number % 4 == 0:
                        lines.append(shop.line("burger", 1, variant=number % 8 == 0))
                    account_id = shop.account(f"Atraso {number}", None, lines)
                    shop.pay(account_id, "cash" if number % 3 else "debit", "total")
            except Exception as error:  # noqa: BLE001 - se informa abajo
                errors.append(str(error))

        threads = [threading.Thread(target=worker, args=(index, 4)) for index in range(4)]
        for thread in threads:
            thread.start()
        for thread in threads:
            thread.join()
        check(not errors, f"Ventas del atraso fallaron: {errors[:3]}")
        generated = time.time() - started
        outbox = pos.outbox_rows()
        baseline = pos.rss_kib()
        log(f"Atraso: {accounts} cuentas en {generated:.1f} s con la nube caída; {outbox} renglones en la salida")
        # Al volver la nube: memoria del servidor cada 100 ms hasta quedar al día.
        mark = nube.api_log_size()
        accepted_before = len(pos.log_events("cloud_batch_accepted"))
        samples = []
        stop = threading.Event()

        def sampler():
            while not stop.is_set():
                samples.append((time.time(), pos.rss_kib()))
                time.sleep(0.1)

        thread = threading.Thread(target=sampler, daemon=True)
        thread.start()
        log_mark = pos.log_path.stat().st_size
        back = time.time()
        nube.mode("api-iniciar")
        try:
            elapsed = pos.wait_synced(timeout=3600, label="después del atraso")
        finally:
            stop.set()
            thread.join()
        accepted = pos.log_events("cloud_batch_accepted")[accepted_before:]
        live = [event for event in accepted if event.get("stream") == "live"]
        requests = nube.api_requests(mark, pos.server_id)
        build = live_build_seconds(requests)
        peak = max(value for _, value in samples) if samples else 0
        heap = gc_trace(pos.log_path, log_mark)
        result = {"cuentas": accounts, "segundos_generar": round(generated, 1), "renglones_de_salida": outbox,
                  "lotes_live": len(live), "registros_live": sum(event.get("records", 0) for event in live),
                  "registros_por_lote_live": [event.get("records", 0) for event in live],
                  "peticiones": [f"{item[0]} {item[1]} {item[2]} {item[4]}ms" for item in requests[:12]],
                  "segundos_hasta_al_dia_desde_que_volvio": round(time.time() - back, 1), "espera": round(elapsed, 1),
                  "armado_live_segundos_aprox": build, "rss_antes_kib": baseline, "rss_pico_kib": peak,
                  "rss_despues_kib": pos.rss_kib(), "peticiones_a_la_nube": len(nube.api_requests(mark, pos.server_id)),
                  "montón_go": heap}
        self.note("atraso", "resultado", result)
        log(f"Atraso: al día en {result['segundos_hasta_al_dia_desde_que_volvio']} s; {result['registros_live']} registros "
            f"en {result['lotes_live']} lotes live; memoria {baseline} → pico {peak} KiB")
        self.check_all("atraso", legacy=True)

    # Paso 3, con más detalle: la misma venta alternando la red, para separar el efecto de la red del ruido de la máquina.

    def scenario_latency(self):
        pos, shop, nube = self.pos, self.shop, self.nube
        pos.wait_synced(label="antes de medir")
        if shop.shift_id is None:
            shop.open_shift("500")
        sample = self.options.muestras
        blocks = ["normal", "colgada", "normal", "caida", "normal", "lenta", "normal", "cortada", "normal"]
        modes = {"colgada": ("colgar",), "lenta": ("lenta", "3s"), "cortada": ("cortar",)}
        latency = {}
        sending = {}
        for block in blocks:
            if block == "caida":
                nube.mode("api-detener")
            elif block in modes:
                nube.mode(*modes[block])
            # Trabajo para el envío en este estado, y se mide cuando el envío ya lo está intentando: con la nube colgada
            # o lenta, mientras el ciclo tiene su candado 7820148312 y espera a la nube; caída o cortada, cuando ya
            # registró el error (y está en su espera creciente).
            self.day_operations(f"Medición {block}")
            if block in ("colgada", "lenta"):
                pos.wait_state(lambda state: pos.sync_lock_held() and state["batches"], 120, f"El envío con la nube {block}")
            elif block != "normal":
                pos.wait_state(lambda state: state["error"], 120, f"El envío con la nube {block}")
            values = self.measure(sample)
            if block in ("colgada", "lenta"):
                sending[block] = pos.sync_lock_held()
            latency.setdefault(block, []).extend(values)
            if block == "caida":
                nube.mode("api-iniciar")
            elif block in modes:
                nube.mode("normal")
            if block != "normal":
                pos.wait_synced(timeout=900, label=f"después de medir con la nube {block}")
        pos.wait_synced(timeout=900, label="después de medir")
        result = {name: latency_summary(values) for name, values in latency.items()}
        self.note("latencia", "venta_ms", result)
        self.note("latencia", "envio_esperando_a_la_nube_al_terminar_de_medir", sending)
        log("Venta medida (mediana ms): " + ", ".join(f"{name} {value['mediana_ms']}" for name, value in result.items()))

    # Paso 5: desvincular desde la nube.

    def scenario_unlink(self):
        pos, shop, nube = self.pos, self.shop, self.nube
        pos.wait_synced(label="antes de desvincular")
        batches_before = int(nube.scalar("SELECT count(*) FROM ingest.batches WHERE branch_id = :'p1'::uuid",
                                         self.branch_id))
        nube.admin("desvincular", "--sucursal", self.branch_id)
        if shop.shift_id is None:
            # Solo con «vincular,desvincular» (etapa N2): nadie abrió el turno que necesita el cobro.
            shop.open_shift("500")
        account_id = shop.account("Después de desvincular", "Mesa 10", [shop.line("soda", 1)])
        shop.pay(account_id, "cash", "total", received="50")
        pos.wait_state(lambda state: state["stopped"], 180, "Desvincular desde la nube")
        status = pos.cloud_status()
        check(status.get("state") == "stopped", f"El POS no dejó de enviar: {status.get('state')}")
        stopped = status.get("stopped") or {}
        check(stopped.get("code") == "installation_unlinked", f"El estado no dice que se desvinculó: {stopped}")
        time.sleep(3 * int(self.options.intervalo.rstrip("s") or 5))
        batches_after = int(nube.scalar("SELECT count(*) FROM ingest.batches WHERE branch_id = :'p1'::uuid",
                                        self.branch_id))
        check(batches_after == batches_before, "La nube recibió lotes después de desvincular")
        self.note("desvincular", "resultado", {"estado": status["state"], "detenido": stopped,
                                               "lotes_despues": batches_after - batches_before})
        log("Desvinculada desde la nube: el POS dejó de enviar y su estado lo dice")


    # Etapa N3: la conexión automática (contrato 1.1.0, sección 5 bis; especificación §5), por las rutas de Go de otro
    # servidor de prueba.

    def auto_check(self, pos, state, label):
        """POST cloud/auto-check, una consulta fresca (si la guardada sigue, espera su reutilización), con ese estado."""
        view = pos.call("POST", "cloud/auto-check", {}, timeout=180)
        if not view.get("fresh"):
            time.sleep(view.get("recheck_wait_seconds", 0) + 0.3)
            view = pos.call("POST", "cloud/auto-check", {}, timeout=180)
        check(view.get("fresh"), f"{label}: la consulta no se hizo")
        check(view.get("state") == state, f"{label}: se esperaba {state} y la consulta dijo {view.get('state')} "
                                          f"{(view.get('error') or {}).get('code')}")
        check(view.get("server_id") == pos.server_id and view.get("address") == self.nube.address + "/api/v1",
              f"{label}: el server_id o la dirección de la consulta")
        return view

    def auto_link(self, pos, intent, target, status=200, code=None):
        """POST cloud/auto-link con el aviso aceptado (versión 2), la intención y el destino que mostró la consulta, con
        su branch_id (etapa N3.1, contrato 1.1.1: Go lo manda como expected_branch_id)."""
        shown = {"account_name": target["account_name"], "branch_name": target["branch_name"]}
        if target.get("branch_id"):
            shown["branch_id"] = target["branch_id"]
        body = {"intent": intent, "notice_accepted": True, "notice_version": AUTO_NOTICE_VERSION, "target": shown}
        result_status, result = pos.request("POST", "cloud/auto-link", body, timeout=180)
        error = result.get("error", {}) if isinstance(result, dict) else {}
        check(result_status == status and (code is None or error.get("code") == code),
              f"auto-link {intent}: se esperaba {status} {code or ''} y llegó {result_status} {error.get('code')}")
        return result if status == 200 else error

    def wait_auto_saved(self, pos, condition, label, timeout=60):
        """Espera lo guardado de la consulta de fondo en GET cloud/auto-check (es local: no llama a la nube)."""
        deadline = time.time() + timeout
        saved = None
        while time.time() < deadline:
            saved = pos.call("GET", "cloud/auto-check")
            if condition(saved):
                return saved
            time.sleep(0.5)
        raise Falla(f"{label}: la consulta de fondo no llegó: {saved}")

    def scenario_auto(self):
        nube = self.nube
        # Los límites por dirección de la nube viven en su memoria (10 vinculaciones y 5 rechazadas por hora): en cero.
        nube.mode("api-reiniciar")
        since = nube.api_log_size()
        pos = Pos(self.options, "automatica", self.options.puerto + 2)
        pos.extra_env = {"ADEL_TEST_CLOUD_ADDRESS": nube.address, "ADEL_TEST_CLOUD_AUTO_REUSE": "2s"}
        simulator = Path(self.options.trabajo) / "simulador"
        try:
            pos.create()
            pos.start()
            pos.setup("Restaurante de la conexión automática", self.options.zona)
            license_id, activation_id = new_id(), new_id()
            folder = pos.folder

            def license(revision):
                filename = folder / f"auto-{revision}.lic"
                content = pos.issue_license(filename, cloud=True, license_id=license_id, activation_id=activation_id,
                                            revision=revision)
                pos.import_license(filename)
                return content

            # Sin la sucursal: la consulta de fondo (tras aceptar la licencia) y la de la pantalla dicen branch_not_ready,
            # con la clave; sin el aviso de la pantalla principal.
            license(2)
            saved = self.wait_auto_saved(pos, lambda saved: saved.get("check"), "branch_not_ready de fondo")
            check(saved["check"]["state"] == "branch_not_ready" and saved["notice"] is None,
                  f"Sin sucursal, la consulta de fondo: {saved}")
            view = self.auto_check(pos, "branch_not_ready", "Sin sucursal")
            check(view["link_code"] and view["intent"] is None and view["message"], "branch_not_ready: la clave y el texto")
            self.note("automatica", "branch_not_ready", {"fondo": saved["check"]["state"], "clave": view["link_code"]})

            # La sucursal con ese license_id y una revisión nueva: la consulta de fondo dice ready y aparece el aviso.
            self.account_id = None
            self.new_branch(license_id, "Sucursal automática")
            branch_id, account_id = self.branch_id, self.account_id
            license(3)
            saved = self.wait_auto_saved(pos, lambda saved: saved.get("notice"), "ready de fondo")
            check(saved["notice"]["license_id"] == license_id and saved["notice"]["license_revision"] == 3,
                  f"El aviso de la pantalla principal: {saved['notice']}")
            ready = self.auto_check(pos, "ready", "Lista para conectar")
            target = ready["target"]
            check(target["branch_name"] == "Sucursal automática" and target["replaces_installation"] is False and
                  ready["intent"] == "connect" and ready["link_code"], f"ready: {ready}")
            # Etapa N3.1 (contrato 1.1.1): la consulta trae el branch_id de la sucursal.
            check(target.get("branch_id") == branch_id, f"ready sin el branch_id de la sucursal: {target}")
            # Ningún camino vincula sin el aviso: sin notice_accepted, CLOUD_NOTICE_REQUIRED en los tres intent.
            for intent in ("connect", "recover", "replace"):
                names = {"account_name": target["account_name"], "branch_name": target["branch_name"]}
                code, body = pos.request("POST", "cloud/auto-link", {"intent": intent, "target": names}, timeout=60)
                check(code == 400 and body.get("error", {}).get("code") == "CLOUD_NOTICE_REQUIRED",
                      f"Sin el aviso ({intent}): {code} {body}")
            linked = self.auto_link(pos, "connect", target)
            check(linked.get("linked") and linked["link"]["branch_name"] == "Sucursal automática", "Aceptar y conectar")
            link_id = linked["link"]["link_id"]
            cloud_link = nube.scalar("SELECT count(*) FROM core.links WHERE branch_id = :'p1'::uuid "
                                     "AND server_id = :'p2'::uuid AND unlinked_at IS NULL", branch_id, pos.server_id)
            check(cloud_link == "1", f"La nube no tiene la vinculación de este servidor: {cloud_link!r}")
            method = pos.scalar("SELECT after_state->>'method' FROM app.audit_events WHERE action='cloud.linked' "
                                "ORDER BY occurred_at DESC LIMIT 1")
            check(method == "auto", f"La auditoría no dice el método automático: {method!r}")
            accepted = pos.scalar("SELECT after_state->'target'->>'branch_id' FROM app.audit_events "
                                  "WHERE action='cloud.linked' ORDER BY occurred_at DESC LIMIT 1")
            check(accepted == branch_id, f"La auditoría no guarda el branch_id aceptado: {accepted!r}")
            elapsed = pos.wait_synced(timeout=300, label="después de conectar sin clave")
            self.note("automatica", "ready_conectar", {"link_id_de_la_nube": bool(link_id), "vinculaciones_activas": cloud_link,
                                                       "metodo": method, "segundos_al_dia": round(elapsed, 1)})
            log("Conectada sin clave (ready → Aceptar y conectar) y al día")

            # already_linked y recuperar: «Desconectar solo en esta computadora» con la nube caída; la nube sigue
            # vinculada, la consulta dice already_linked (sin la clave) y «Recuperar la conexión» conserva la vinculación.
            nube.mode("api-detener")
            result = pos.call("POST", "cloud/unlink", {"confirmed": True, "force": True}, timeout=180)
            check(result.get("cloud_unlinked") is False and not result["status"]["linked"], f"Desconectar solo aquí: {result}")
            nube.mode("api-iniciar")
            recover = self.auto_check(pos, "already_linked", "Ya vinculada en la nube")
            check(recover["intent"] == "recover" and recover["link_code"] is False, f"already_linked: {recover}")
            recovered = self.auto_link(pos, "recover", recover["target"])
            check(recovered.get("linked") and recovered["link"]["link_id"] == link_id,
                  "Recuperar la conexión debía conservar la vinculación")
            pos.wait_synced(timeout=300, label="después de recuperar la conexión")
            self.note("automatica", "already_linked_recuperar", {"misma_vinculacion": True})
            log("Recuperada la conexión (already_linked → Recuperar la conexión) con la misma vinculación")

            # Desconectar (by_installation: la bandera sigue encendida): la consulta vuelve a decir ready (guía 1 bis.6).
            pos.call("POST", "cloud/unlink", {"confirmed": True}, timeout=180)
            self.auto_check(pos, "ready", "Después de desconectar")

            # La bandera apagada: auto_link_disabled, con la clave.
            nube.admin("sucursal-auto", "--sucursal", branch_id, "--estado", "apagada")
            disabled = self.auto_check(pos, "auto_link_disabled", "Bandera apagada")
            check(disabled["link_code"] and disabled["intent"] is None and disabled["message"], f"auto_link_disabled: {disabled}")
            nube.admin("sucursal-auto", "--sucursal", branch_id, "--estado", "encendida")

            # La cuenta suspendida, y la sucursal suspendida: account_suspended, sin la clave ni nada que vincule.
            nube.admin("cuenta-suspender", "--cuenta", account_id)
            suspended = self.auto_check(pos, "account_suspended", "Cuenta suspendida")
            check(suspended["link_code"] is False and suspended["intent"] is None and "suspendida" in suspended["message"],
                  f"account_suspended (cuenta): {suspended}")
            nube.admin("cuenta-reactivar", "--cuenta", account_id)
            nube.run("sucursal-suspender", "--sucursal", branch_id)
            self.auto_check(pos, "account_suspended", "Sucursal suspendida")
            nube.run("sucursal-reactivar", "--sucursal", branch_id)
            self.auto_check(pos, "ready", "Reactivadas")
            self.note("automatica", "bandera_y_suspension", {"apagada": disabled["state"], "suspendida": suspended["state"],
                                                              "clave_con_suspension": suspended["link_code"]})
            log("Bandera apagada (auto_link_disabled con la clave) y cuenta o sucursal suspendidas (sin la clave)")

            # El reemplazo: el simulador de la nube es la otra computadora (una revisión mayor, como una transferencia).
            simulator.mkdir(mode=0o700, parents=True, exist_ok=True)
            nube.run("sim", "identidad", "crear", "--carpeta", str(simulator))
            nube.run("sim", "licencia-dev", "--carpeta", str(simulator), "--cloud-dias", "30", "--licencia", license_id,
                     "--revision", "4")
            nube.run("sim", "vincular-auto", "--carpeta", str(simulator), "--url", nube.address)
            license(5)
            available = self.auto_check(pos, "replacement_available", "Otra computadora conectada")
            check(available["intent"] == "replace" and available["replacement"] is None and
                  available["target"]["replaces_installation"] is True and available["link_code"],
                  f"replacement_available: {available}")
            rejected = self.auto_link(pos, "replace", available["target"], status=409, code="CLOUD_REJECTED")
            check(rejected["details"]["cloud_code"] == "replacement_pending_approval", f"Pedir el cambio: {rejected}")
            requested = pos.scalar("SELECT after_state->>'server_id' FROM app.audit_events "
                                   "WHERE action='cloud.replacement_requested' ORDER BY occurred_at DESC LIMIT 1")
            check(requested == pos.server_id, f"cloud.replacement_requested: {requested!r}")
            pending = self.auto_check(pos, "replacement_pending", "Solicitud pendiente")
            check(pending["replacement"]["status"] == "pending" and pending["replacement"]["requested_at"] and
                  pending["intent"] is None, f"replacement_pending: {pending}")
            nube.run("reemplazo-rechazar", "--sucursal", branch_id)
            refused = self.auto_check(pos, "replacement_rejected", "Rechazada")
            check(refused["replacement"]["decided_at"] and refused["intent"] == "replace", f"replacement_rejected: {refused}")
            self.auto_link(pos, "replace", refused["target"], status=409, code="CLOUD_REJECTED")
            nube.run("reemplazo-aprobar", "--sucursal", branch_id)
            approved = self.auto_check(pos, "ready_replacing", "Aprobada")
            check(approved["intent"] == "connect" and approved["target"]["replaces_installation"] is True,
                  f"ready_replacing: {approved}")
            replaced = self.auto_link(pos, "connect", approved["target"])
            check(replaced.get("linked"), "Conectar con el reemplazo aprobado")
            other = nube.run("sim", "estado", "--carpeta", str(simulator), check_ok=False)
            check("installation_unlinked" in other, f"La otra computadora no quedó desvinculada: {other[-300:]}")
            audited = pos.scalar("SELECT after_state->>'replaced_installation' FROM app.audit_events "
                                 "WHERE action='cloud.linked' ORDER BY occurred_at DESC LIMIT 1")
            check(audited == "true", f"replaced_installation: {audited!r}")
            pos.wait_synced(timeout=300, label="después del reemplazo")
            self.note("automatica", "reemplazo", {"pendiente": pending["state"], "rechazada": refused["state"],
                                                  "aprobada": approved["state"], "otra": "installation_unlinked"})
            log("Reemplazo: pedir el cambio, rechazo, pedirlo otra vez, aprobación y conectar; la otra quedó desvinculada")
            pos.call("POST", "cloud/unlink", {"confirmed": True}, timeout=180)
            # Lo que este servidor pidió a la nube en la conexión automática (el registro de la API, por su server_id; el
            # simulador no cuenta): cada ruta con su estado y su código.
            with open(nube.api_log, "rb") as source:
                source.seek(since)
                lines = source.read().decode("utf-8", "replace").splitlines()
            counts = {}
            for line in lines:
                fields = dict(re.findall(r'(\w+)=("[^"]*"|\S+)', line))
                path = fields.get("path", "")
                if fields.get("server_id", "").strip('"') == pos.server_id and path.startswith("/api/v1/links/auto"):
                    key = f"{path} {fields.get('status')} {fields.get('code', '').strip(chr(34)) or '-'}"
                    counts[key] = counts.get(key, 0) + 1
            self.note("automatica", "peticiones_de_este_servidor", dict(sorted(counts.items())))
        finally:
            if not self.options.conservar:
                pos.drop()


def gc_trace(path, since):
    """Con GODEBUG=gctrace=1 en el servidor: el montón de Go en cada recolección desde una posición de su bitácora
    («A->B->C MB»: al empezar, al terminar y vivo). Devuelve los máximos, o None sin esas líneas."""
    with open(path, "rb") as source:
        source.seek(since)
        text = source.read().decode("utf-8", "replace")
    sizes = [tuple(int(value) for value in match) for match in re.findall(r"(\d+)->(\d+)->(\d+) MB", text)]
    if not sizes:
        return None
    return {"recolecciones": len(sizes), "max_al_empezar_mb": max(item[0] for item in sizes),
            "max_vivo_mb": max(item[2] for item in sizes)}


def live_build_seconds(requests):
    """El armado live al volver la nube, visto desde la nube: entre la respuesta al lote que estaba pendiente (el primer
    lote aceptado) y el inicio de la petición siguiente (el desafío del primer lote del armado nuevo). Incluye anotar
    el lote aceptado; no incluye enviar."""
    batches = [index for index, item in enumerate(requests) if item[0] == "POST" and item[1] == "/api/v1/batches"
               and item[2] == "200"]
    if not batches or batches[0] + 1 >= len(requests):
        return None
    first, following = requests[batches[0]], requests[batches[0] + 1]
    return round(log_instant(following[3]) - following[4] / 1000 - log_instant(first[3]), 2)


def log_instant(text):
    text = re.sub(r"(\.\d{6})\d+", r"\1", text.strip('"'))
    return datetime.datetime.fromisoformat(text.replace("Z", "+00:00")).timestamp()


def import_package(pos, package, passphrase):
    """Sube un paquete .adelmig por partes, lo analiza y lo importa como el escritorio (la frase nunca se escribe)."""
    data = package.read_bytes()
    started = time.time()
    created = pos.call("POST", "maintenance/legacy/uploads", {"size": len(data),
                                                              "sha256": hashlib.sha256(data).hexdigest()})
    upload_id, size, parts = created["id"], created["part_size"], created["parts"]
    for index in range(parts):
        chunk = data[index * size:(index + 1) * size]
        pos.call("POST", f"maintenance/legacy/uploads/{upload_id}/parts", {
            "index": index, "data": base64.b64encode(chunk).decode(), "sha256": hashlib.sha256(chunk).hexdigest()},
            timeout=120)
    uploaded = time.time() - started
    analysis = pos.call("POST", "maintenance/legacy/analyze", {"upload_id": upload_id, "passphrase": passphrase})
    analysis = wait_run(pos, run_id(analysis))
    analyzed = time.time() - started - uploaded
    start_import = time.time()
    imported = pos.call("POST", "maintenance/legacy/import", {"upload_id": upload_id, "passphrase": passphrase,
                                                              "analysis_run_id": analysis["id"], "confirm": True})
    imported = wait_run(pos, run_id(imported), timeout=7200)
    return {"bytes": len(data), "partes": parts, "segundos_subir": round(uploaded, 1),
            "segundos_analizar": round(analyzed, 1), "segundos_importar": round(time.time() - start_import, 1),
            "con_diferencias": imported.get("with_differences")}


def run_id(started):
    for key in ("run", "pending"):
        if isinstance(started.get(key), dict) and started[key].get("id"):
            return started[key]["id"]
    if started.get("id"):
        return started["id"]
    raise Falla(f"La migración no devolvió su corrida: {list(started.keys())}")


def wait_run(pos, identifier, timeout=1800):
    deadline = time.time() + timeout
    while time.time() < deadline:
        run = pos.call("GET", f"maintenance/legacy/runs/{identifier}")
        run = run.get("run", run)
        if run["status"] == "succeeded":
            return run
        check(run["status"] != "failed", f"La migración falló: {run.get('error_code')}")
        time.sleep(1)
    raise Falla("La migración no terminó a tiempo")


def legacy_by_year(nube, branch_id):
    """Ventas, pagos y cancelaciones del historial anterior por año (lotes vigentes, en la zona del lote)."""
    common = ("WITH vigentes AS (SELECT legacy_batch_id FROM ingest.legacy_batches WHERE branch_id = :'p1'::uuid AND "
              "completed_at IS NOT NULL AND replaced_at IS NULL), zona AS (SELECT (data->>'id')::uuid AS batch_id, "
              "data->>'timezone' AS tz FROM facts.records WHERE branch_id = :'p1'::uuid AND type = "
              "'legacy_import_batches' AND NOT deleted) ")
    sales = nube.sql(common + "SELECT extract(year FROM ((r.data->>'recognized_at')::timestamptz AT TIME ZONE z.tz))::int, "
                     "count(*), sum((r.data->>'net')::numeric), sum((r.data->>'tax')::numeric) FROM facts.records r JOIN "
                     "vigentes v ON v.legacy_batch_id = (r.data->>'batch_id')::uuid JOIN zona z ON z.batch_id = "
                     "v.legacy_batch_id WHERE r.branch_id = :'p1'::uuid AND r.type = 'legacy_sales_recognitions' AND NOT "
                     "r.deleted GROUP BY 1 ORDER BY 1", branch_id)
    payments = nube.sql(common + "SELECT extract(year FROM ((r.data->>'paid_at')::timestamptz AT TIME ZONE z.tz))::int, "
                        "count(*), sum((r.data->>'amount')::numeric) FROM facts.records r JOIN vigentes v ON "
                        "v.legacy_batch_id = (r.data->>'batch_id')::uuid JOIN zona z ON z.batch_id = v.legacy_batch_id "
                        "WHERE r.branch_id = :'p1'::uuid AND r.type = 'legacy_payments' AND NOT r.deleted GROUP BY 1 "
                        "ORDER BY 1", branch_id)
    return {
        "ventas": {row[0]: {"renglones": int(row[1]), "neto": str(money(row[2])), "iva": str(money(row[3]))}
                   for row in sales},
        "pagos": {row[0]: {"pagos": int(row[1]), "importe": str(money(row[2]))} for row in payments},
    }


def legacy_reports_by_year(pos, years):
    """Los reportes de AD-EL POS con «Datos: Solo sistema anterior», un año a la vez."""
    result = {}
    for year in years:
        query = f"period=year&year={year}&data_source=legacy"
        sales, _ = report_totals(pos, "sales.summary", query)
        payments, payments_result = report_totals(pos, "payments.by_method", query)
        result[year] = {"neto": sales.get("net"), "iva": sales.get("tax"), "ventas": sales,
                        "cobrado": payments.get("collected"),
                        "cobros": payments}
    return result


def compare_figures(pos_figures, cloud):
    """Compara lo que ambos lados calculan igual: venta neta e IVA, descuentos y cargos, cobrado, propinas y
    devoluciones, cierres y cortes de caja, cuentas y unidades canceladas. Devuelve las diferencias."""
    problems = []

    def differ(label, left, right):
        if money(left) != money(right):
            problems.append(f"{label}: POS {left} nube {right}")

    sales = pos_figures["ventas"] or {}
    differ("venta neta", sales.get("net"), cloud["ventas"]["neto"])
    differ("IVA", sales.get("tax"), cloud["ventas"]["iva"])
    differ("descuentos", sales.get("discount"), cloud["ventas"]["descuento"])
    differ("cargos", sales.get("charge"), cloud["ventas"]["cargo"])
    payments = pos_figures["cobros"] or {}
    differ("cobros", payments.get("payments"), cloud["cobros"]["cobros"])
    differ("importe cobrado", payments.get("collected"), cloud["cobros"]["importe"])
    differ("propinas", payments.get("tips"), cloud["cobros"]["propina"])
    differ("devoluciones", payments.get("refunds"), cloud["devoluciones"]["importe"])
    for row in pos_figures["cobros_renglones"] or []:
        side = cloud["cobros"]["por_forma"].get(row.get("method"), {})
        differ(f"cobrado con {row.get('method')}", row.get("collected"), side.get("importe"))
    # Los cierres, con los cortes definitivos de «Cortes parciales y cierres» (cash.cuts, por el instante del corte,
    # como la nube por closed_at). «Turnos de caja» (cash.shifts) agrupa por la fecha comercial del turno, que es la
    # fecha de apertura sin la hora de inicio del día (docs/CASH_SHIFTS_AND_RECONCILIATION.md): pasada la medianoche
    # cae en otro día que el periodo y no sirve para comparar por instantes.
    cuts = pos_figures["cortes"] or []
    finals = [row for row in cuts if str(row.get("cut", "")).startswith("Corte definitivo")]
    closures = cloud["cierres"]
    expected = sum(money(row.get("expected_mxn")) for row in finals)
    difference = sum(money(row.get("difference_mxn")) for row in finals)
    differ("esperado en los cierres", expected, closures["esperado_mxn"])
    differ("diferencia en los cierres", difference, closures["diferencia_mxn"])
    differ("contado en los cierres", expected + difference, closures["contado_mxn"])
    partial = sum(1 for row in cuts if str(row.get("cut", "")).startswith("Corte parcial"))
    differ("cortes parciales", partial, cloud["cortes_de_caja"].get("partial", 0))
    differ("cortes definitivos", len(finals), cloud["cortes_de_caja"].get("final", 0))
    voided = pos_figures["cuentas_canceladas"] or {}
    differ("cuentas canceladas", len(pos_figures["cuentas_canceladas_renglones"] or []),
           cloud["cuentas_canceladas"]["cuentas"])
    differ("unidades de cuentas canceladas", voided.get("cancelled_units"), cloud["cuentas_canceladas"]["unidades"])
    differ("importe de cuentas canceladas", voided.get("cancelled_amount"), cloud["cuentas_canceladas"]["importe"])
    cancelled = pos_figures["productos_cancelados"] or {}
    units = cloud["unidades_canceladas"].values()
    differ("unidades canceladas (tres caminos)", cancelled.get("quantity"), sum(item["unidades"] for item in units))
    differ("importe de unidades canceladas", cancelled.get("amount"), sum(money(item["total"]) for item in units))
    return problems


def main():
    parser = argparse.ArgumentParser(description=__doc__.split("\n\n")[0])
    parser.add_argument("--nube", required=True, help="carpeta de la nube local (con nube.sh)")
    parser.add_argument("--trabajo", required=True, help="carpeta nueva para el servidor de prueba y el resumen")
    parser.add_argument("--servidor", default=str(ROOT / "bin/ad-el-pos-server"), help="binario del servidor Go")
    parser.add_argument("--license-test", default=str(ROOT / "bin/license-test"), help="binario de license-test")
    parser.add_argument("--pg-bin", default="/opt/homebrew/opt/postgresql@18/bin")
    parser.add_argument("--pg-port", type=int, default=55499, help="clúster aislado (superusuario postgres sin "
                                                                     "contraseña y el rol adel_app)")
    parser.add_argument("--pg-password", default=os.environ.get("ADEL_E2E_APP_PASSWORD", ""),
                        help="contraseña de adel_app (o ADEL_E2E_APP_PASSWORD)")
    parser.add_argument("--puerto", type=int, default=8730, help="escucha local del servidor de prueba")
    parser.add_argument("--puerto-licencias", type=int, default=8739, help="loopback sin nadie (licencias)")
    parser.add_argument("--intervalo", default="5s", help="ADEL_TEST_CLOUD_INTERVAL del servidor de prueba")
    parser.add_argument("--muestras", type=int, default=30, help="ventas medidas en cada estado de la red")
    parser.add_argument("--atraso-cuentas", type=int, default=1200, help="cuentas del atraso largo")
    parser.add_argument("--escenarios", default="vincular,dia,respaldo,historial,atraso,desvincular")
    parser.add_argument("--historial-paquete", help="paquete .adelmig (la frase por la entrada estándar)")
    parser.add_argument("--zona", default="America/Monterrey")
    parser.add_argument("--cortar-en", type=int, default=0,
                        help="historial-paquete: detener la nube 40 s cuando la carga inicial va en este por ciento")
    parser.add_argument("--conservar", action="store_true", help="no borrar la base ni detener el servidor")
    options = parser.parse_args()
    check(options.pg_port not in FORBIDDEN_PORTS and options.puerto not in FORBIDDEN_PORTS, "Puerto prohibido")
    Path(options.trabajo).mkdir(mode=0o700, parents=True, exist_ok=True)
    scenarios = [name.strip() for name in options.escenarios.split(",") if name.strip()]
    test = Prueba(options)
    status = 0
    try:
        if "historial-paquete" in scenarios:
            check(options.historial_paquete, "Falta --historial-paquete")
            passphrase = sys.stdin.readline().rstrip("\r\n")
            check(passphrase, "La frase de paso va por la entrada estándar")
            test.prepare("real", options.zona, seed=False, cloud=True)
            pos = test.pos
            first = test.license
            test.scenario_history(Path(options.historial_paquete), passphrase, cut=False, scenario="historial-real")
            passphrase = None
            test.new_branch(first["license_id"], "Sucursal con el historial")
            started = time.time()
            pos.call("POST", "cloud/link", {"address": test.nube.address, "link_code": test.link_code(),
                                            "notice_accepted": True, "notice_version": NOTICE_VERSION}, timeout=180)
            cut = test.cut_during_load(options.cortar_en) if options.cortar_en else None
            elapsed = pos.wait_synced(timeout=14400, label="la carga inicial con el historial")
            total = time.time() - started
            result = {"segundos": round(total, 1), "espera": round(elapsed, 1), "corte": cut}
            if cut:
                result["segundos_sin_el_corte"] = round(total - cut["segundos_perdidos"], 1)
            test.note("historial-real", "carga_inicial", result)
            log(f"Carga inicial con el historial: {time.time() - started:.1f} s")
            test.check_all("historial-real", legacy=True)
            test.compare_legacy("historial-real")
        else:
            # Etapa N3: «automatica» sola no necesita el servidor sintético (usa el suyo).
            if scenarios != ["automatica"]:
                test.prepare("sintetico", options.zona)
            for name in scenarios:
                log(f"== Escenario {name}")
                {"vincular": test.scenario_link, "dia": test.scenario_day, "respaldo": test.scenario_restore,
                 "historial": test.scenario_clean_history, "atraso": test.scenario_backlog,
                 "desvincular": test.scenario_unlink, "latencia": test.scenario_latency,
                 "automatica": test.scenario_auto}[name]()
        log("PRUEBA CONTRA LA NUBE LOCAL: TODO BIEN")
    except Falla as error:
        log(f"FALLA: {error}")
        test.summary["falla"] = str(error)
        status = 1
    finally:
        test.save()
        try:
            test.nube.mode("normal")
        except Falla:
            pass
        if test.pos is not None and not options.conservar:
            test.pos.drop()
    return status


if __name__ == "__main__":
    sys.exit(main())
