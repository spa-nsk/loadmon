package config

import "testing"

func TestEffectiveSaveDataScheduleEnabled(t *testing.T) {
	var cfg *JsonConfig
	if !cfg.EffectiveSaveDataScheduleEnabled() {
		t.Fatal("nil-конфиг должен разрешать расписание по умолчанию")
	}
	cfg = &JsonConfig{}
	if !cfg.EffectiveSaveDataScheduleEnabled() {
		t.Fatal("без поля расписание должно быть включено")
	}
	f := false
	cfg.SaveDataScheduleEnabled = &f
	if cfg.EffectiveSaveDataScheduleEnabled() {
		t.Fatal("SaveDataScheduleEnabled=false должен отключать расписание")
	}
	tr := true
	cfg.SaveDataScheduleEnabled = &tr
	if !cfg.EffectiveSaveDataScheduleEnabled() {
		t.Fatal("SaveDataScheduleEnabled=true должен включать расписание")
	}
}
