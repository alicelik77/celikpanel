package core

import "testing"

func TestInstallRequiresManagedRepository(t *testing.T) {
	tests := []struct {
		name            string
		service         *ManagedService
		selectedPackage string
		want            bool
		wantErr         bool
	}{
		{name: "nil service"},
		{name: "no repository", service: &ManagedService{}},
		{name: "required repository", service: &ManagedService{Repo: &ManagedRepo{ID: "vendor", Required: true}}, want: true},
		{name: "optional repository distro default", service: &ManagedService{Repo: &ManagedRepo{ID: "pgdg", PackagePattern: `^postgresql-[0-9]+$`}}, selectedPackage: "postgresql"},
		{name: "optional repository exact vendor version", service: &ManagedService{Repo: &ManagedRepo{ID: "pgdg", PackagePattern: `^postgresql-[0-9]+$`}}, selectedPackage: "postgresql-18", want: true},
		{name: "partial match is rejected", service: &ManagedService{Repo: &ManagedRepo{ID: "vendor", PackagePattern: `postgresql-[0-9]+`}}, selectedPackage: "prefix-postgresql-18-suffix"},
		{name: "invalid trusted pattern fails closed", service: &ManagedService{Repo: &ManagedRepo{ID: "broken", PackagePattern: `(`}}, selectedPackage: "postgresql-18", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := InstallRequiresManagedRepository(tt.service, tt.selectedPackage)
			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Fatalf("InstallRequiresManagedRepository(...) = %v, want %v", got, tt.want)
			}
		})
	}
}

// Beta-1 lab, 17 Dec 2026: a system library a vendor may install is one of
// the repository's closed shared lists, and only Sury's libpcre2-8-0 is one.
func TestAVendorsSystemLibrariesAreItsSharedPackages(t *testing.T) {
	for _, service := range ManagedServices {
		if service.Repo == nil {
			continue
		}
		shared := map[string]bool{}
		for _, name := range append(append([]string{}, service.Repo.SharedPackages...), service.Repo.SharedWhenNeeded...) {
			shared[name] = true
		}
		for _, name := range service.Repo.SystemLibraries {
			if !shared[name] {
				t.Fatalf("%s names system library %s outside its shared packages", service.Repo.ID, name)
			}
		}
	}
	if !RepoSystemLibrary("sury", "libpcre2-8-0") {
		t.Fatal("Sury's libpcre2-8-0 is not said as a system library")
	}
	for _, c := range [][2]string{{"sury", "php-common"}, {"pgdg", "libpq5"}, {"pgdg", "libpcre2-8-0"}, {"", "libpcre2-8-0"}} {
		if RepoSystemLibrary(c[0], c[1]) {
			t.Fatalf("%s %s said as a system library", c[0], c[1])
		}
	}
}
