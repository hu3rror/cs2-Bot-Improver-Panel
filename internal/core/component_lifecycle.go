package core

import (
	"context"
	"errors"
	"fmt"
)

type ComponentLifecycleService interface {
	SeedCatalog() Catalog
	LoadCatalog(context.Context) (Catalog, CatalogLoadResult)
	InspectUpstreamPatch(string, Catalog) UpstreamPatchInspection
	InstallUpstreamPatch(context.Context, UpstreamPatchInstallRequest, func(int64, int64)) (PatchInstallResult, error)
	InspectUpstreamUninstall(string, string) UpstreamPatchUninstallInspection
	UninstallUpstreamPatch(context.Context, UpstreamPatchUninstallRequest, func(int64, int64)) (UpstreamPatchUninstallResult, error)
	LatestUpstreamTag(context.Context) (string, error)
	PreInstallFileBackups() (PreInstallFileBackupListing, error)
	InspectLegacyAdoption(string, string, Catalog) LegacyAdoptionInspection
	AdoptLegacyUpstreamPatch(context.Context, LegacyUpstreamPatchAdoptionRequest, func(int64, int64)) (LegacyUpstreamPatchAdoptionResult, error)
	InspectLocalSkins(string, string) LocalSkinsInspection
	ReadLocalSkinsStore(string) (SkinRecordStore, error)
	SaveLocalSkinsStore(string, string, SkinRecordStore) (SkinRecordStore, error)
	EnableLocalSkinPlugin(context.Context, LocalSkinPluginEnableRequest, func(int64, int64)) (LocalSkinPluginInstallResult, error)
	LinkLocalSkinPlugin(string, string) error
	UnlinkLocalSkinPlugin(string, string) error
	UninstallLocalSkinPlugin(context.Context, LocalSkinPluginUninstallRequest, func(int64, int64)) (LocalSkinPluginUninstallResult, error)
	MigrateLegacyLocalSkins(context.Context, LocalSkinLegacyMigrationRequest, func(int64, int64)) (LocalSkinLegacyMigrationResult, error)
}

type UpstreamPatchInstallRequest struct {
	CSGO           string
	Entry          CatalogEntry
	InstalledEntry *CatalogEntry
	StateDir       string
	Difficulty     string
}

type componentLifecycleService struct {
	source  TrustedCatalogSource
	loadErr error
}

func NewComponentLifecycleService() ComponentLifecycleService {
	return NewComponentLifecycleServiceWithSource(NewTrustedCatalogSource)
}

func NewComponentLifecycleServiceWithSource(loadSource func() (TrustedCatalogSource, error)) ComponentLifecycleService {
	source, err := loadSource()
	if err != nil {
		seed, seedErr := SeedCatalog()
		loadErr := err
		if seedErr != nil {
			seed = Catalog{Version: CatalogVersion}
			loadErr = errors.Join(err, fmt.Errorf("seed catalog: %w", seedErr))
		}
		return componentLifecycleService{
			source:  TrustedCatalogSource{seed: seed},
			loadErr: fmt.Errorf("create trusted catalog source: %w", loadErr),
		}
	}
	return componentLifecycleService{source: source}
}

func (s componentLifecycleService) SeedCatalog() Catalog {
	return s.source.Seed()
}

func (s componentLifecycleService) LoadCatalog(ctx context.Context) (Catalog, CatalogLoadResult) {
	if s.loadErr != nil {
		return s.source.Seed(), CatalogLoadResult{Kind: CatalogFromSeed, Err: s.loadErr}
	}
	return s.source.Load(ctx)
}

func (s componentLifecycleService) InspectUpstreamPatch(csgo string, catalog Catalog) UpstreamPatchInspection {
	return InspectUpstreamPatch(csgo, catalog)
}

func (s componentLifecycleService) InstallUpstreamPatch(ctx context.Context, request UpstreamPatchInstallRequest, progress func(int64, int64)) (PatchInstallResult, error) {
	return InstallUpstreamPatchWithCustom(ctx, request.CSGO, request.Entry, request.InstalledEntry, progress, request.StateDir, request.Difficulty)
}

func (s componentLifecycleService) InspectUpstreamUninstall(csgo, stateDir string) UpstreamPatchUninstallInspection {
	return InspectUpstreamUninstall(csgo, stateDir)
}

func (s componentLifecycleService) UninstallUpstreamPatch(ctx context.Context, request UpstreamPatchUninstallRequest, progress func(int64, int64)) (UpstreamPatchUninstallResult, error) {
	return UninstallUpstreamPatchWithProgress(ctx, request.CSGO, request.StateDir, progress)
}

func (s componentLifecycleService) LatestUpstreamTag(ctx context.Context) (string, error) {
	return LatestReleaseTag(ctx)
}

func (s componentLifecycleService) PreInstallFileBackups() (PreInstallFileBackupListing, error) {
	return ListPreInstallFileBackups()
}

func (s componentLifecycleService) InspectLegacyAdoption(csgo, stateDir string, catalog Catalog) LegacyAdoptionInspection {
	return InspectLegacyAdoption(csgo, stateDir, catalog)
}

func (s componentLifecycleService) AdoptLegacyUpstreamPatch(ctx context.Context, request LegacyUpstreamPatchAdoptionRequest, progress func(int64, int64)) (LegacyUpstreamPatchAdoptionResult, error) {
	return AdoptLegacyUpstreamPatchWithProgress(ctx, request, progress)
}

func (s componentLifecycleService) InspectLocalSkins(csgo, stateDir string) LocalSkinsInspection {
	return InspectLocalSkins(csgo, stateDir)
}

func (s componentLifecycleService) InspectLocalSkinsWithRunning(csgo, stateDir string, running bool) LocalSkinsInspection {
	return InspectLocalSkinsWithRunning(csgo, stateDir, running)
}

func (s componentLifecycleService) ReadLocalSkinsStore(stateDir string) (SkinRecordStore, error) {
	return LoadSkinStore(stateDir)
}

func (s componentLifecycleService) SaveLocalSkinsStore(csgo, stateDir string, store SkinRecordStore) (SkinRecordStore, error) {
	return SaveSkinStoreForGame(csgo, stateDir, store)
}

func (s componentLifecycleService) MigrateLegacyLocalSkins(ctx context.Context, request LocalSkinLegacyMigrationRequest, progress func(int64, int64)) (LocalSkinLegacyMigrationResult, error) {
	return MigrateLegacyLocalSkinsContext(ctx, request, progress)
}
