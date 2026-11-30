package api

import "testing"

func TestAdultRe(t *testing.T) {
	for name, want := range map[string]bool{
		"Shadow Manga (+18)": true, "Foo 18+": true, "Bar (NSFW)": true, "Baz Hentai": true,
		"Shadow Manga": false, "MangaOni": false, "Manga18Fx": false, "Adultos": true,
	} {
		if adultRe.MatchString(name) != want {
			t.Errorf("%q: esperaba %v", name, want)
		}
	}
}

// Sin ajuste general: la versión +18 va apagada salvo que se elija en la extensión; quien tenía «Contenido +18 = sí»
// (antes de la v0.2.2) la conserva en lo que ya tenía instalado.
func TestAdultMigrate(t *testing.T) {
	e := newTestEnv(t)
	st := e.s.St
	enabled := func(id string) (on int) {
		st.DB.QueryRow(`SELECT enabled FROM source WHERE id=?`, id).Scan(&on)
		return
	}
	for _, x := range [][2]string{{"D", "Delta"}, {"D18", "Delta (+18)"}} {
		st.DB.Exec(`INSERT INTO source(id,pkg,name,lang,base_url,enabled,status) VALUES(?,'pkg.d',?,'en','https://example.com',1,'ok')`, x[0], x[1])
	}
	e.s.ApplyAdult()
	if enabled("D18") != 0 {
		t.Fatal("la versión +18 tendría que ir apagada por defecto")
	}

	st.Set("cfg.adult", "sí")
	st.Set("adult.migrated", "")
	e.s.migrateAdult()
	e.s.ApplyAdult()
	if enabled("D18") != 1 || st.Get("adult.src.D", "") != "1" {
		t.Fatal("con el ajuste antiguo en «sí» tendría que seguir activa")
	}
	st.Set("adult.src.D", "0") // después manda lo que se elija en la extensión
	e.s.migrateAdult()
	e.s.ApplyAdult()
	if enabled("D18") != 0 {
		t.Fatal("la migración solo se hace una vez")
	}
}
