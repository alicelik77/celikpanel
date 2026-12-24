package enginebridge

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"strings"

	"github.com/alicelik/celikpanel/internal/remotebackup"
)

// What the Panel itself does with a store at the place, beside the engine:
// which store it is, whether there is anything at all, taking back this
// server's own locks, and removing it whole.
//
// Panelin uzak yerdeki depoya kendisinin yaptıkları: hangi depo olduğunu
// okumak, kendi kilidini geri almak, depoyu bütünüyle silmek.

// Found is what lies in a mailbox's folder at the place.
type Found struct {
	// Identity tells one store from every other; it never changes while the
	// store lives. "" when there is no store.
	Identity string
	// Empty: the store's settings file is there and has no content. Settings
	// are never empty, whatever the passphrase is: the place lost what was
	// written, and nothing opens such a store any more.
	Empty bool
	// Other: there is something in the folder although there is no store.
	Other bool
}

// Look reads what lies in the folder. Only an answer of the place counts as
// "nothing there"; everything else is an error.
func Look(ctx context.Context, store remotebackup.Store, folder string) (Found, error) {
	body, err := store.Get(ctx, folder+"/config")
	if err == nil {
		defer body.Close()
		sum := sha256.New()
		size, err := io.Copy(sum, io.LimitReader(body, 1<<20))
		if err != nil {
			return Found{}, err
		}
		if size == 0 {
			// An answer that was cut short is no empty file: the place has to
			// say the size, too.
			object, err := store.Stat(ctx, folder+"/config")
			if err != nil {
				return Found{}, err
			}
			if object.Size != 0 {
				return Found{}, &remotebackup.Error{Kind: remotebackup.KindIntegrity, Op: "get", Message: "the storage sent nothing of a file that is not empty"}
			}
			return Found{Empty: true}, nil
		}
		return Found{Identity: hex.EncodeToString(sum.Sum(nil))}, nil
	}
	if remotebackup.KindOf(err) != remotebackup.KindNotFound {
		return Found{}, err
	}
	// Making a store writes its key first. A key alone is what a cut-off
	// beginning leaves: it opens nothing and is taken away.
	for _, kind := range []string{"snapshots", "index", "data"} {
		objects, err := list(ctx, store, folder+"/"+kind+"/")
		if err != nil {
			return Found{}, err
		}
		if len(objects) > 0 {
			return Found{Other: true}, nil
		}
	}
	return Found{}, removeAll(ctx, store, folder+"/keys/")
}

// Copies names every copy that lies in the store, whoever sent it: the
// engine keeps one object for each, named as the copy.
func Copies(ctx context.Context, store remotebackup.Store, folder string) ([]string, error) {
	return objectNames(ctx, store, folder+"/snapshots/")
}

func objectNames(ctx context.Context, store remotebackup.Store, prefix string) ([]string, error) {
	objects, err := list(ctx, store, prefix)
	names := []string{}
	for _, one := range objects {
		if name := one.Key[strings.LastIndexByte(one.Key, '/')+1:]; objectName.MatchString(name) {
			names = append(names, name)
		}
	}
	return names, err
}

func list(ctx context.Context, store remotebackup.Store, prefix string) ([]remotebackup.Object, error) {
	objects, err := store.List(ctx, prefix)
	if remotebackup.KindOf(err) == remotebackup.KindNotFound {
		err = nil
	}
	return objects, err
}

func removeAll(ctx context.Context, store remotebackup.Store, prefix string) error {
	objects, err := list(ctx, store, prefix)
	for _, one := range objects {
		if err == nil {
			err = store.Delete(ctx, one.Key)
		}
	}
	return err
}

// LocksThere names the locks that lie in the store, whoever put them there.
func LocksThere(ctx context.Context, store remotebackup.Store, folder string) ([]string, error) {
	return objectNames(ctx, store, folder+"/locks/")
}

// Unlock takes back locks of runs that ended. The names are those a bridge
// noted: a run reaches the store only through its bridge, so when that is
// closed its locks are certainly dead. A lock of anybody else is not touched.
func Unlock(ctx context.Context, store remotebackup.Store, folder string, names []string, gone func(string)) error {
	for _, name := range names {
		if !objectName.MatchString(name) {
			continue
		}
		if err := store.Delete(ctx, folder+"/locks/"+name); err != nil {
			return err
		}
		gone(name)
	}
	return nil
}

// Remove deletes the whole store: the list of copies first, so that what is
// left of a cut-off removal never looks like a store with copies; the
// settings last, so that a second try still finds a store. Trying again goes
// on where it stopped.
func Remove(ctx context.Context, store remotebackup.PartStore, folder string) error {
	for _, kind := range []string{"snapshots", "index", "data", "locks", "keys"} {
		if err := removeAll(ctx, store, folder+"/"+kind+"/"); err != nil {
			return err
		}
	}
	if err := store.Delete(ctx, folder+"/config"); err != nil {
		return err
	}
	return store.RemoveFolder(ctx, folder)
}
