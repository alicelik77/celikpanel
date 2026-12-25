package main

// packageManagerAdmissionBusyProbe answers whether a package task is running
// for the admission of a new operation, where the Agent's own read-only package
// queries are not package activity (own_package_query_linux.go). Every other
// caller asks packageManagerMutationBusyProbe. It stands in its own file
// because the recovery checker is built from a fixed list of sources and must
// not know this exception.
// Yeni işlemin kabulü aynı soruyu sorar; Ajanın kendi salt-okur sorguları
// orada paket etkinliği sayılmaz. Kurtarma denetleyicisi bu istisnayı bilmez;
// bu yüzden ayrı dosyadadır.
var packageManagerAdmissionBusyProbe = realPackageManagerAdmissionBusy

func packageManagerAdmissionBusy() (bool, error) {
	return packageManagerAdmissionBusyProbe()
}
