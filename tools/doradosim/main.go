// Команда doradosim — эмулятор REST API СХД Huawei Dorado/OceanStor
// (DeviceManager REST, порт 8088, HTTPS с самоподписанным сертификатом) для
// локального стенда Loadmon.
//
// Повторяет конверт ответов реального массива ({"data":…,"error":{"code":0}}),
// вход по сессии (/sessions → iBaseToken + deviceid) и те эндпоинты, которые
// реально вызывают cmdb-сборщики Loadmon через go-dorado-sdk:
//
//	/system                     ёмкость (Мб)
//	/enclosure                  полки (CTE — управление, DAE — данные)
//	/disk, /disk/{id}           список (по полке) и полные атрибуты диска
//	/storagepool                пул и проценты
//	/controller                 контроллеры (CPUUSAGE)
//	/performace_statistic/cur_statistic_data   текущие KPI (IOPS/полоса/латентность)
//	/get_realtime_power_consumption            мощность, Вт
//	/lun, /host, /lun/associate                тома и хосты
//
// Запуск:
//
//	go run ./tools/doradosim -addr 127.0.0.1:8088 -user spaview -password pass6
//
// Учётные данные в Loadmon заданы исторически: логин "spaview", пароль из
// utilities.GetKeyData("spaview") (в этой сборке — "pass6"); адрес берётся из
// models.StorageSystems.IpAddress (порт 8088 зашит в cmdb).
package main

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math"
	"math/big"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	deviceID   = "2102351MOCK01"
	sessionTok = "mock-base-token"
)

type obj = map[string]any

type server struct {
	user, password string
	enclosures     []obj
	disks          map[string]obj // ID -> полная запись
	disksByEnc     map[string][]obj
	luns           []obj
	pools          []obj
	controllers    []obj
	hosts          []obj
}

func main() {
	addr := flag.String("addr", "127.0.0.1:8088", "адрес HTTPS-прослушивания")
	user := flag.String("user", "spaview", "логин (как в cmdb)")
	password := flag.String("password", "pass6", "пароль (utilities.GetKeyData(\"spaview\"))")
	flag.Parse()

	srv := newState(*user, *password)
	cert, err := selfSignedCert()
	if err != nil {
		log.Fatalf("doradosim: сертификат: %v", err)
	}

	s := &http.Server{
		Addr:              *addr,
		Handler:           srv,
		TLSConfig:         &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12},
		ReadHeaderTimeout: 10 * time.Second,
	}
	log.Printf("doradosim: https://%s/deviceManager/rest (deviceid=%s, полок=%d, дисков=%d, LUN=%d)",
		*addr, deviceID, len(srv.enclosures), len(srv.disks), len(srv.luns))
	log.Fatal(s.ListenAndServeTLS("", ""))
}

func newState(user, password string) *server {
	s := &server{user: user, password: password, disks: map[string]obj{}, disksByEnc: map[string][]obj{}}

	s.enclosures = []obj{
		{"ID": "1", "NAME": "CTE0", "LOCATION": "CTE0", "MANUFACTURER": "Huawei", "MODEL": "Dorado 5000 V6",
			"SERIALNUMBER": "SN-CTE0-MOCK", "SLOTNUM": "0", "BUSID": "0", "HEALTHSTATUS": "1", "TYPE": 1},
		{"ID": "2", "NAME": "DAE0", "LOCATION": "DAE0", "MANUFACTURER": "Huawei", "MODEL": "DAE",
			"SERIALNUMBER": "SN-DAE0-MOCK", "SLOTNUM": "1", "BUSID": "1", "HEALTHSTATUS": "1", "TYPE": 0},
	}

	diskSpecs := []struct{ enc string; slot, model, serial, kind string; sectors int64; size int }{
		{"1", "0", "SSD960", "DISK-CTE0-0", "SSD", 1953125000, 520},
		{"1", "1", "SSD960", "DISK-CTE0-1", "SSD", 1953125000, 520},
		{"2", "0", "SSD1920", "DISK-DAE0-0", "SSD", 3906250000, 520},
		{"2", "1", "SSD1920", "DISK-DAE0-1", "SSD", 3906250000, 520},
		{"2", "2", "NL-SAS", "DISK-DAE0-2", "SAS", 7812500000, 520},
	}
	for i, d := range diskSpecs {
		id := fmt.Sprintf("0%d", i)
		full := obj{
			"ID": id, "PARENTID": d.enc, "ENCLOSUREID": d.enc, "SLOTNUM": d.slot,
			"MANUFACTURER": "Huawei", "MODEL": d.model, "SERIALNUMBER": d.serial,
			"DISKTYPE": d.kind, "SECTORS": strconv.FormatInt(d.sectors, 10), "SECTORSIZE": strconv.Itoa(d.size),
			"LOGICTYPE": "0", "HEALTHSTATUS": "1", "RUNNINGSTATUS": "27",
		}
		s.disks[id] = full
		s.disksByEnc[d.enc] = append(s.disksByEnc[d.enc], obj{"ID": id, "PARENTID": d.enc, "ENCLOSUREID": d.enc})
	}

	s.pools = []obj{
		{"ID": "0", "NAME": "Pool0", "DESCRIPTION": "Тестовый пул", "HEALTHSTATUS": "1",
			"USERTOTALCAPACITY": "104857600", "USERFREECAPACITY": "39321600",
			"USERCONSUMEDCAPACITYPERCENTAGE": "62.5"},
	}

	s.controllers = []obj{
		{"ID": "0A", "TYPE": 207, "HEALTHSTATUS": "1", "RUNNINGSTATUS": "27", "CPUUSAGE": "37"},
		{"ID": "0B", "TYPE": 207, "HEALTHSTATUS": "1", "RUNNINGSTATUS": "27", "CPUUSAGE": "29"},
	}

	s.hosts = []obj{{"ID": "1", "NAME": "esxi-nsk-01"}}

	for i := 0; i < 4; i++ {
		sz := int64(1073741824) * int64(1024+512*i) // 1 ТБ, 1.5 ТБ, 2 ТБ, 2.5 ТБ
		s.luns = append(s.luns, obj{
			"ID": strconv.Itoa(i), "NAME": fmt.Sprintf("LUN_DORADO_%02d", i+1),
			"WWN": fmt.Sprintf("6000C29%028d", i), "CAPACITY": strconv.FormatInt(sz, 10),
			"ALLOCCAPACITY": strconv.FormatInt(sz, 10), "SECTORSIZE": "512",
			"PARENTID": "0", "HEALTHSTATUS": "1",
			"ENABLECOMPRESSION": "false", "ENABLESMARTDEDUP": "false",
		})
	}
	return s
}

// ServeHTTP маршрутизирует запросы вида /deviceManager/rest/{deviceid}/{resource}.
func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/deviceManager/rest/")
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) == 0 || parts[0] == "" {
		writeErr(w, 404, "not found")
		return
	}

	// Вход: POST /deviceManager/rest/xx/sessions
	if len(parts) >= 2 && parts[0] == "xx" && parts[1] == "sessions" && r.Method == http.MethodPost {
		var body struct {
			Username string `json:"username"`
			Password string `json:"password"`
			Scope    int    `json:"scope"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeErr(w, 1077949061, "bad login body")
			return
		}
		if body.Username != s.user || body.Password != s.password {
			writeErr(w, 1077949061, "user name or password is incorrect")
			return
		}
		writeData(w, obj{"deviceid": deviceID, "iBaseToken": sessionTok})
		return
	}

	if r.Header.Get("iBaseToken") != sessionTok {
		writeErr(w, 1077949069, "session expired")
		return
	}

	// /<deviceid>/<resource...>
	if len(parts) < 2 || parts[0] != deviceID {
		writeErr(w, 404, "unknown device")
		return
	}
	res := parts[1]
	sub := ""
	if len(parts) > 2 {
		sub = parts[2]
	}

	switch res {
	case "sessions":
		writeData(w, obj{})
	case "system":
		writeData(w, obj{
			"ID": "0", "NAME": "Dorado5000-V6-MOCK", "SERIALNUMBER": "SN-SYSTEM-MOCK",
			"PRODUCTVERSION": "6.1.8", "TOTALCAPACITY": "104857600", "USEDCAPACITY": "65536000",
			"HEALTHSTATUS": "1",
		})
	case "enclosure":
		writeData(w, s.enclosures)
	case "disk":
		if sub != "" {
			d, ok := s.disks[sub]
			if !ok {
				writeErr(w, 1077939721, "disk not found")
				return
			}
			writeData(w, d)
			return
		}
		encID := r.URL.Query().Get("ASSOCIATEOBJID")
		if encID != "" {
			writeData(w, s.disksByEnc[encID])
			return
		}
		all := make([]obj, 0, len(s.disks))
		for _, d := range s.disks {
			all = append(all, obj{"ID": d["ID"], "PARENTID": d["PARENTID"], "ENCLOSUREID": d["ENCLOSUREID"]})
		}
		writeData(w, all)
	case "storagepool":
		writeData(w, s.pools)
	case "controller":
		writeData(w, s.controllers)
	case "lun":
		if sub == "associate" {
			writeData(w, s.luns)
			return
		}
		writeData(w, s.luns)
	case "host":
		writeData(w, s.hosts)
	case "performace_statistic":
		writeData(w, s.statistic(r))
	case "get_realtime_power_consumption":
		writeData(w, obj{"powerConsumptionValue": fmt.Sprintf("%.0f", 4200+200*math.Sin(float64(time.Now().Unix())/300))})
	default:
		writeErr(w, 1077949729, "unsupported resource: "+res)
	}
}

// statistic отдаёт текущие KPI контроллера: коды индикаторов приходят в
// запросе (CMO_STATISTIC_DATA_ID_LIST), значения — CSV в том же порядке.
func (s *server) statistic(r *http.Request) []obj {
	q := r.URL.Query()
	uuid := q.Get("CMO_STATISTIC_UUID")
	if uuid == "" {
		uuid = "207:0A"
	}
	ids := q.Get("CMO_STATISTIC_DATA_ID_LIST")
	if ids == "" {
		ids = "23,25,26,28,384,385"
	}
	t := float64(time.Now().Unix())
	// Базовые значения по кодам: IOPS чтения/записи, полоса МБ/с, латентность мкс.
	base := map[string]float64{
		"23": 1200, "25": 3400, "26": 85, "28": 210,
		"384": 1800, "385": 2400, // латентность, мкс
	}
	vals := make([]string, 0, 8)
	for _, id := range strings.Split(ids, ",") {
		id = strings.TrimSpace(id)
		v, ok := base[id]
		if !ok {
			v = 10
		}
		v = v * (1 + 0.15*math.Sin(t/240+float64(len(vals))))
		vals = append(vals, strconv.FormatFloat(v, 'f', 3, 64))
	}
	return []obj{{
		"CMO_STATISTIC_UUID":      uuid,
		"CMO_STATISTIC_DATA_ID_LIST": ids,
		"CMO_STATISTIC_DATA_LIST":    strings.Join(vals, ","),
		"CMO_STATISTIC_TIMESTAMP":    strconv.FormatInt(time.Now().UnixMilli(), 10),
	}}
}

func writeData(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(obj{
		"data":  data,
		"error": obj{"code": 0, "description": "", "suggestion": ""},
	})
}

func writeErr(w http.ResponseWriter, code int, desc string) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(obj{
		"data":  nil,
		"error": obj{"code": code, "description": desc, "suggestion": ""},
	})
}

// selfSignedCert создаёт самоподписанный сертификат: SDK всё равно ходит с
// InsecureSkipVerify, но только по https.
func selfSignedCert() (tls.Certificate, error) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return tls.Certificate{}, err
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "doradosim"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(24 * time.Hour * 365),
		KeyUsage:     x509.KeyUsageKeyEncipherment | x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		IPAddresses:  []net.IP{net.ParseIP("127.0.0.1")},
		DNSNames:     []string{"localhost"},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		return tls.Certificate{}, err
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}, nil
}
