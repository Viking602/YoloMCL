package launcher

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"
)

const (
	horizonRepo                  = "horizon-rust/horizon"
	horizonMirrorBaseURL         = "https://dl.playhorizon.dev"
	horizonMirrorReleasesURL     = "https://dl.playhorizon.dev/releases.json"
	horizonMirrorDownloadBaseURL = "https://dl.playhorizon.dev"
	horizonMirrorCatalogURL      = "https://dl.playhorizon.dev/catalog.json"
	horizonMirrorCatalogSigURL   = "https://dl.playhorizon.dev/catalog.json.sig"
	horizonGitHubReleasesURL     = "https://api.github.com/repos/horizon-rust/horizon/releases?per_page=30"
	horizonDownloadBaseURL       = "https://github.com/horizon-rust/horizon/releases/download"
	horizonCatalogDomainPrefix   = "horizon mirror catalog v1\n"
	horizonDefaultMinecraft      = "26.3"
	horizonDefaultJavaMajor      = 25
	horizonReleasesCacheTTL      = 5 * time.Minute
	horizonIncompleteCacheTTL    = 30 * time.Second
	horizonSumsFile              = "SHA256SUMS"
	horizonSigFile               = "SHA256SUMS.sig"
	horizonSigV2File             = "SHA256SUMS.v2.sig"
	horizonInstalledMarker       = ".installed"
)

// Public release signing keys from horizon-rust/horizon
// (crates/horizon-release-sign/release-keys.txt).
var horizonReleaseKeyBase64 = []string{
	"MU4oiIQcCxkZvbwSjjXs7SySCuM6ywRQ3nGaJYZG0gw=",
}

// Public mirror signing keys from Horizon's official dl.playhorizon.dev channel
// (0.2.109-mirror.3+). Signs catalog.json over "horizon mirror catalog v1\n" + bytes.
var horizonMirrorKeyBase64 = []string{
	"V4a7mn8/j+ZY8ODTTkQffeARbodRO+jYO+Z5LUykoe8=",
}

type horizonVersionMeta struct {
	BuildID     string `json:"buildId"`
	ReleaseTag  string `json:"releaseTag,omitempty"`
	ReleaseName string `json:"releaseName,omitempty"`
	Minecraft   string `json:"minecraft"`
	JavaMajor   int    `json:"javaMajor,omitempty"`
	Asset       string `json:"asset,omitempty"`
}

// HorizonRelease describes one downloadable build published by Horizon.
type HorizonRelease struct {
	BuildID       string `json:"buildId"`
	ReleaseTag    string `json:"releaseTag"`
	Name          string `json:"name"`
	Minecraft     string `json:"minecraft"`
	AssetName     string `json:"assetName"`
	AssetSize     int64  `json:"assetSize"`
	AssetURL      string `json:"assetUrl"`
	PublishedAt   string `json:"publishedAt"`
	Nightly       bool   `json:"nightly"`
	Prerelease    bool   `json:"prerelease"`
	HasSDKJSON    bool   `json:"-"`
	DownloadBase  string `json:"-"`
	SDKURL        string `json:"-"`
	SDKSHA256     string `json:"-"`
	CatalogSigned bool   `json:"-"`
	AssetSHA256   string `json:"-"`
}

type horizonReleaseCache struct {
	expiresAt time.Time
	releases  []HorizonRelease
}

type horizonTestConfig struct {
	apiURL         string
	mirrorURL      string
	downloadURL    string
	catalogURL     string
	catalogSigURL  string
	manifestURL    string
	modIndexURL    string
	modFallbackURL string
	modMirrorBase  string
	keys           []ed25519.PublicKey
	mirrorKeys     []ed25519.PublicKey
	goos           string
	goarch         string
}

type horizonLocalizedError struct {
	zh, en string
}

func (e *horizonLocalizedError) Error() string { return e.zh }

func (e *horizonLocalizedError) LocalizedMessage(en bool) string {
	if en && e.en != "" {
		return e.en
	}
	return e.zh
}

func horizonErr(zh, en string) error {
	return &horizonLocalizedError{zh: zh, en: en}
}

type horizonAPIOption struct {
	Name  string  `json:"name"`
	Value *string `json:"value"`
}

type horizonPrepareAPI struct {
	LaunchAPI     string             `json:"launch_api"`
	Horizon       string             `json:"horizon"`
	Minecraft     string             `json:"minecraft"`
	JavaMajor     int                `json:"java_major"`
	Schema        int                `json:"schema"`
	OutputVersion int                `json:"output_version"`
	Options       []horizonAPIOption `json:"options"`
	ExitCodes     []int              `json:"exit_codes"`
}

func (a horizonPrepareAPI) hasOption(name string) bool {
	for _, opt := range a.Options {
		if opt.Name == name {
			return true
		}
	}
	return false
}

type horizonClientAPI struct {
	LaunchAPI       string             `json:"launch_api"`
	Horizon         string             `json:"horizon"`
	Minecraft       string             `json:"minecraft"`
	CrashReportLine string             `json:"crash_report_line"`
	Options         []horizonAPIOption `json:"options"`
	ExitCodes       []int              `json:"exit_codes"`
}

func (a horizonClientAPI) hasOption(name string) bool {
	for _, opt := range a.Options {
		if opt.Name == name {
			return true
		}
	}
	return false
}

func compatibleHorizonLaunchAPI(version string) bool {
	parts := strings.Split(strings.TrimSpace(version), ".")
	return len(parts) >= 2 && parts[0] == "0" && parts[1] == "1"
}

func horizonTrustedKeys(override []ed25519.PublicKey) ([]ed25519.PublicKey, error) {
	return decodeHorizonEd25519Keys(override, horizonReleaseKeyBase64, "内置 Horizon 签名公钥无效", "Built-in Horizon signing key is invalid")
}

func horizonTrustedMirrorKeys(override []ed25519.PublicKey) ([]ed25519.PublicKey, error) {
	return decodeHorizonEd25519Keys(override, horizonMirrorKeyBase64, "内置 Horizon 镜像签名公钥无效", "Built-in Horizon mirror signing key is invalid")
}

func decodeHorizonEd25519Keys(override []ed25519.PublicKey, rawList []string, zhErr, enErr string) ([]ed25519.PublicKey, error) {
	if len(override) > 0 {
		return override, nil
	}
	keys := make([]ed25519.PublicKey, 0, len(rawList))
	for _, raw := range rawList {
		b, err := base64.StdEncoding.DecodeString(strings.TrimSpace(raw))
		if err != nil || len(b) != ed25519.PublicKeySize {
			return nil, horizonErr(zhErr, enErr)
		}
		keys = append(keys, ed25519.PublicKey(b))
	}
	return keys, nil
}

// horizonPlatformAssets returns the primary (and optional fallback) archive name
// for the given Go OS/architecture pair, matching Horizon's release matrix.
func horizonPlatformAssets(goos, goarch string) (primary, fallback string, ok bool) {
	switch goos {
	case "windows":
		switch goarch {
		case "amd64":
			return "horizon-windows-x64.zip", "", true
		case "arm64":
			return "horizon-windows-arm64.zip", "horizon-windows-x64.zip", true
		}
	case "linux":
		if goarch == "amd64" {
			return "horizon-linux-x86_64.tar.gz", "", true
		}
	case "darwin":
		switch goarch {
		case "arm64":
			return "horizon-macos-arm64.zip", "", true
		case "amd64":
			return "horizon-macos-x64.zip", "", true
		}
	}
	return "", "", false
}

func isValidISODate(s string) bool {
	if len(s) != 10 {
		return false
	}
	_, err := time.Parse("2006-01-02", s)
	return err == nil
}

func isLowerHex(s string) bool {
	if len(s) < 7 || len(s) > 40 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return false
		}
	}
	return true
}

// parseHorizonNightlyTitle strictly parses Horizon's signed nightly title
// ("Nightly YYYY-MM-DD · <commit>") into "nightly-YYYY-MM-DD-<commit>".
func parseHorizonNightlyTitle(title string) (string, bool) {
	rest, ok := strings.CutPrefix(title, "Nightly ")
	if !ok {
		return "", false
	}
	date, commit, ok := strings.Cut(rest, " · ")
	if !ok || !isValidISODate(date) || !isLowerHex(commit) {
		return "", false
	}
	return "nightly-" + date + "-" + commit, true
}

func isHorizonNightlyTag(tag string) bool {
	if tag == "nightly" {
		return true
	}
	rest, ok := strings.CutPrefix(tag, "nightly-")
	return ok && isValidISODate(rest)
}

func isHorizonGameTag(tag string) bool {
	if len(tag) < 2 || tag[0] != 'v' {
		return false
	}
	if strings.HasPrefix(tag, "launcher@") || strings.HasPrefix(tag, "launcher-v") || strings.HasPrefix(tag, "sdk-") {
		return false
	}
	return tag[1] >= '0' && tag[1] <= '9'
}

func validHorizonBuildID(id string) bool {
	if id == "" || len(id) > 96 || id == "." || id == ".." {
		return false
	}
	for i := 0; i < len(id); i++ {
		c := id[i]
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-' || c == '_' || c == '.') {
			return false
		}
	}
	return true
}

func horizonEscapePathComponent(text string) string {
	var b strings.Builder
	b.Grow(len(text))
	for i := 0; i < len(text); i++ {
		c := text[i]
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-' || c == '_' || c == '.' || c == '@' || c == '+' {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}

func horizonAssetURL(downloadBase, tag, name string) string {
	return strings.TrimRight(downloadBase, "/") + "/" + horizonEscapePathComponent(tag) + "/" + horizonEscapePathComponent(name)
}

type horizonGitHubRelease struct {
	TagName     string `json:"tag_name"`
	Name        string `json:"name"`
	Draft       bool   `json:"draft"`
	Prerelease  bool   `json:"prerelease"`
	PublishedAt string `json:"published_at"`
	Assets      []struct {
		Name string `json:"name"`
		Size int64  `json:"size"`
	} `json:"assets"`
}

func parseHorizonReleases(raw []horizonGitHubRelease, primaryAsset, fallbackAsset, downloadBase string) []HorizonRelease {
	byBuild := map[string]HorizonRelease{}
	for _, r := range raw {
		if r.Draft {
			continue
		}
		nightly := isHorizonNightlyTag(r.TagName)
		if !nightly && !isHorizonGameTag(r.TagName) {
			continue
		}
		buildID := r.TagName
		if nightly {
			parsed, ok := parseHorizonNightlyTitle(r.Name)
			if !ok {
				continue
			}
			buildID = parsed
		}
		if !validHorizonBuildID(buildID) {
			continue
		}
		var assetName string
		var assetSize int64
		var hasSDK bool
		for _, a := range r.Assets {
			if a.Name == "sdk.json" {
				hasSDK = true
			}
			if a.Name == primaryAsset {
				assetName = a.Name
				assetSize = a.Size
			}
		}
		if assetName == "" && fallbackAsset != "" {
			for _, a := range r.Assets {
				if a.Name == fallbackAsset {
					assetName = a.Name
					assetSize = a.Size
					break
				}
			}
		}
		if assetName == "" {
			continue
		}
		rel := HorizonRelease{
			BuildID:      buildID,
			ReleaseTag:   r.TagName,
			Name:         r.Name,
			Minecraft:    horizonDefaultMinecraft,
			AssetName:    assetName,
			AssetSize:    assetSize,
			AssetURL:     horizonAssetURL(downloadBase, r.TagName, assetName),
			PublishedAt:  r.PublishedAt,
			Nightly:      nightly,
			Prerelease:   r.Prerelease && r.TagName != "nightly",
			HasSDKJSON:   hasSDK,
			DownloadBase: downloadBase,
		}
		if hasSDK {
			rel.Minecraft = "" // only this build's SDK can identify its game
		}
		// Prefer the canonical "nightly" tag when both "nightly" and "nightly-YYYY-MM-DD"
		// point to the same build.
		if prev, exists := byBuild[buildID]; exists {
			if prev.ReleaseTag == "nightly" && rel.ReleaseTag != "nightly" {
				continue
			}
		}
		byBuild[buildID] = rel
	}
	out := make([]HorizonRelease, 0, len(byBuild))
	for _, rel := range byBuild {
		out = append(out, rel)
	}
	sortHorizonReleases(out)
	return out
}

func sortHorizonReleases(out []HorizonRelease) {
	slices.SortFunc(out, func(a, b HorizonRelease) int {
		if a.PublishedAt != b.PublishedAt {
			return strings.Compare(b.PublishedAt, a.PublishedAt)
		}
		aLatest := a.ReleaseTag == "nightly"
		bLatest := b.ReleaseTag == "nightly"
		if aLatest != bLatest {
			if aLatest {
				return -1
			}
			return 1
		}
		return strings.Compare(b.BuildID, a.BuildID)
	})
}

type horizonMirrorCatalog struct {
	Format   int                           `json:"format"`
	Seq      int                           `json:"seq"`
	IssuedAt string                        `json:"issued_at"`
	Bases    []string                      `json:"bases"`
	Releases []horizonMirrorCatalogRelease `json:"releases"`
}

type horizonMirrorCatalogRelease struct {
	Tag   string                     `json:"tag"`
	Build *horizonMirrorCatalogBuild `json:"build"`
	Files []horizonMirrorCatalogFile `json:"files"`
}

type horizonMirrorCatalogBuild struct {
	Title       string `json:"title"`
	PublishedAt string `json:"published_at"`
	Commit      string `json:"commit"`
	Notes       string `json:"notes"`
}

type horizonMirrorCatalogFile struct {
	Name   string `json:"name"`
	Path   string `json:"path"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

func isValidHex64(s string) bool {
	if len(s) != 64 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return true
}

func validHorizonCatalogPath(p string) bool {
	if p == "" || strings.HasPrefix(p, "/") || strings.ContainsAny(p, "\\:?#\r\n\t ") {
		return false
	}
	for _, seg := range strings.Split(p, "/") {
		if seg == "" || seg == "." || seg == ".." {
			return false
		}
	}
	return true
}

func validHorizonCatalogBase(rawBase, testHost string) (string, bool) {
	u, err := url.Parse(strings.TrimSpace(rawBase))
	if err != nil || u.Scheme != "https" || u.Host == "" || u.RawQuery != "" || u.Fragment != "" {
		return "", false
	}
	host := strings.ToLower(u.Hostname())
	if testHost != "" && strings.EqualFold(u.Host, testHost) {
		return strings.TrimRight(u.String(), "/"), true
	}
	if host == "dl.playhorizon.dev" || strings.HasSuffix(host, ".playhorizon.dev") {
		return strings.TrimRight(u.String(), "/"), true
	}
	return "", false
}

// verifyHorizonMirrorCatalogSignature verifies an Ed25519 signature over
// "horizon mirror catalog v1\n" + raw catalog JSON bytes against Horizon's
// built-in mirror signing public keys.
func verifyHorizonMirrorCatalogSignature(rawCatalog []byte, sigText string, keys []ed25519.PublicKey) error {
	if len(keys) == 0 {
		return horizonErr("缺少 Horizon 镜像签名公钥，已拒绝目录", "No Horizon mirror public key available; catalog refused")
	}
	msg := make([]byte, 0, len(horizonCatalogDomainPrefix)+len(rawCatalog))
	msg = append(msg, horizonCatalogDomainPrefix...)
	msg = append(msg, rawCatalog...)
	for _, line := range strings.Split(sigText, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		sig, err := base64.StdEncoding.DecodeString(line)
		if err != nil || len(sig) != ed25519.SignatureSize {
			continue
		}
		for _, pub := range keys {
			if ed25519.Verify(pub, msg, sig) {
				return nil
			}
		}
	}
	return horizonErr(
		"Horizon 官方镜像目录数字签名校验未通过，已拒绝使用",
		"Horizon mirror catalog signature verification failed; catalog refused",
	)
}

func parseHorizonCatalogReleases(cat horizonMirrorCatalog, primaryAsset, fallbackAsset, testHost string) []HorizonRelease {
	if cat.Format != 1 || cat.Seq < 1 {
		return nil
	}
	var baseURL string
	for _, cand := range cat.Bases {
		if valid, ok := validHorizonCatalogBase(cand, testHost); ok {
			baseURL = valid
			break
		}
	}
	if baseURL == "" {
		return nil
	}
	var out []HorizonRelease
	for _, r := range cat.Releases {
		if r.Build == nil || !validHorizonBuildID(r.Tag) {
			continue
		}
		nightly := strings.HasPrefix(r.Tag, "nightly-") || r.Tag == "nightly"
		if !nightly && !isHorizonGameTag(r.Tag) {
			continue
		}
		var picked *horizonMirrorCatalogFile
		var sdkFile *horizonMirrorCatalogFile
		for i := range r.Files {
			f := &r.Files[i]
			if !validHorizonCatalogPath(f.Path) || f.Size <= 0 || !isValidHex64(f.SHA256) {
				continue
			}
			if f.Name == "sdk.json" {
				sdkFile = f
			}
			if f.Name == primaryAsset {
				picked = f
			}
		}
		if picked == nil && fallbackAsset != "" {
			for i := range r.Files {
				f := &r.Files[i]
				if f.Name == fallbackAsset && validHorizonCatalogPath(f.Path) && f.Size > 0 && isValidHex64(f.SHA256) {
					picked = f
					break
				}
			}
		}
		if picked == nil {
			continue
		}
		name := strings.TrimSpace(r.Build.Title)
		if name == "" {
			name = r.Tag
		}
		rel := HorizonRelease{
			BuildID:       r.Tag,
			ReleaseTag:    r.Tag,
			Name:          name,
			Minecraft:     horizonDefaultMinecraft,
			AssetName:     picked.Name,
			AssetSize:     picked.Size,
			AssetURL:      baseURL + "/" + picked.Path,
			PublishedAt:   strings.TrimSpace(r.Build.PublishedAt),
			Nightly:       nightly,
			Prerelease:    nightly,
			DownloadBase:  baseURL,
			CatalogSigned: true,
			AssetSHA256:   strings.ToLower(picked.SHA256),
		}
		if sdkFile != nil {
			rel.Minecraft = ""
			rel.HasSDKJSON = true
			rel.SDKURL = baseURL + "/" + sdkFile.Path
			rel.SDKSHA256 = strings.ToLower(sdkFile.SHA256)
		}
		out = append(out, rel)
	}
	sortHorizonReleases(out)
	return out
}

func mergeHorizonReleaseLists(primary, secondary []HorizonRelease) []HorizonRelease {
	byBuild := make(map[string]HorizonRelease, len(primary)+len(secondary))
	for _, rel := range secondary {
		byBuild[rel.BuildID] = rel
	}
	for _, rel := range primary {
		byBuild[rel.BuildID] = rel
	}
	out := make([]HorizonRelease, 0, len(byBuild))
	for _, rel := range byBuild {
		out = append(out, rel)
	}
	sortHorizonReleases(out)
	return out
}

// parseHorizonSHA256SUMS parses standard sha256sum lines ("<hex>  <file>" or "<hex> *<file>").
func parseHorizonSHA256SUMS(text string) (map[string]string, error) {
	out := map[string]string{}
	for _, raw := range strings.Split(text, "\n") {
		line := strings.TrimRight(raw, "\r")
		if strings.TrimSpace(line) == "" {
			continue
		}
		hexSum, rest, ok := strings.Cut(line, " ")
		if !ok {
			return nil, horizonErr("Horizon SHA256SUMS 格式无效", "Invalid Horizon SHA256SUMS format")
		}
		if len(rest) > 0 && (rest[0] == ' ' || rest[0] == '*') {
			rest = rest[1:]
		}
		if len(hexSum) != 64 || rest == "" {
			return nil, horizonErr("Horizon SHA256SUMS 格式无效", "Invalid Horizon SHA256SUMS format")
		}
		lower := strings.ToLower(hexSum)
		for i := 0; i < len(lower); i++ {
			c := lower[i]
			if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
				return nil, horizonErr("Horizon SHA256SUMS 包含无效哈希", "Invalid checksum in Horizon SHA256SUMS")
			}
		}
		out[rest] = lower
	}
	return out, nil
}

// verifyHorizonReleaseSignature verifies an Ed25519 signature over
// "horizon release <signedTag>\n" + sums against the built-in Horizon release keys.
func verifyHorizonReleaseSignature(signedTag string, sums []byte, sigText string, keys []ed25519.PublicKey) error {
	if len(keys) == 0 {
		return horizonErr("缺少 Horizon 发布签名公钥，拒绝安装", "No Horizon release public key available; installation refused")
	}
	msg := make([]byte, 0, len("horizon release \n")+len(signedTag)+len(sums))
	msg = append(msg, "horizon release "...)
	msg = append(msg, signedTag...)
	msg = append(msg, '\n')
	msg = append(msg, sums...)
	for _, line := range strings.Split(sigText, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		sig, err := base64.StdEncoding.DecodeString(line)
		if err != nil || len(sig) != ed25519.SignatureSize {
			continue
		}
		for _, pub := range keys {
			if ed25519.Verify(pub, msg, sig) {
				return nil
			}
		}
	}
	return horizonErr(
		fmt.Sprintf("Horizon %s 的数字签名校验未通过，已中止安装", signedTag),
		fmt.Sprintf("Signature verification failed for Horizon %s; installation aborted", signedTag),
	)
}

type horizonChannelEndpoints struct {
	primaryAPIURL        string
	primaryDownloadBase  string
	fallbackAPIURL       string
	fallbackDownloadBase string
	catalogURL           string
	catalogSigURL        string
	goos                 string
	goarch               string
	releaseKeys          []ed25519.PublicKey
	mirrorKeys           []ed25519.PublicKey
	testCatalogHost      string
}

func (s *Service) horizonEndpoints() horizonChannelEndpoints {
	ep := horizonChannelEndpoints{
		primaryAPIURL:        horizonMirrorReleasesURL,
		primaryDownloadBase:  horizonMirrorDownloadBaseURL,
		fallbackAPIURL:       horizonGitHubReleasesURL,
		fallbackDownloadBase: horizonDownloadBaseURL,
		catalogURL:           horizonMirrorCatalogURL,
		catalogSigURL:        horizonMirrorCatalogSigURL,
		goos:                 runtime.GOOS,
		goarch:               runtime.GOARCH,
	}
	if cfg := s.horizonTest; cfg != nil {
		if cfg.apiURL != "" {
			ep.primaryAPIURL = cfg.apiURL
			ep.fallbackAPIURL = cfg.mirrorURL
			ep.catalogURL = ""
			ep.catalogSigURL = ""
		} else if cfg.mirrorURL != "" {
			ep.primaryAPIURL = cfg.mirrorURL
			ep.fallbackAPIURL = ""
			ep.catalogURL = ""
			ep.catalogSigURL = ""
		}
		if cfg.downloadURL != "" {
			ep.primaryDownloadBase = cfg.downloadURL
			ep.fallbackDownloadBase = cfg.downloadURL
		}
		if cfg.catalogURL != "" {
			ep.catalogURL = cfg.catalogURL
			if cfg.catalogSigURL != "" {
				ep.catalogSigURL = cfg.catalogSigURL
			} else {
				ep.catalogSigURL = cfg.catalogURL + ".sig"
			}
			if u, err := url.Parse(cfg.catalogURL); err == nil {
				ep.testCatalogHost = u.Host
			}
		}
		if cfg.goos != "" {
			ep.goos = cfg.goos
		}
		if cfg.goarch != "" {
			ep.goarch = cfg.goarch
		}
		ep.releaseKeys = cfg.keys
		ep.mirrorKeys = cfg.mirrorKeys
	}
	return ep
}

func (s *Service) fetchSmallBytes(ctx context.Context, rawURL string, maxBytes int64) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	resp, err := s.request(ctx, "GET", rawURL, nil, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(b)) > maxBytes {
		return nil, horizonErr("远程校验文件过大", "Remote verification file is too large")
	}
	return b, nil
}

func (s *Service) fetchHorizonMirrorCatalog(ctx context.Context, ep horizonChannelEndpoints, primaryAsset, fallbackAsset string) ([]HorizonRelease, error) {
	if ep.catalogURL == "" || ep.catalogSigURL == "" {
		return nil, nil
	}
	keys, err := horizonTrustedMirrorKeys(ep.mirrorKeys)
	if err != nil {
		return nil, err
	}
	rawCat, err := s.fetchSmallBytes(ctx, ep.catalogURL, 4<<20)
	if err != nil {
		return nil, err
	}
	rawSig, err := s.fetchSmallBytes(ctx, ep.catalogSigURL, 64<<10)
	if err != nil {
		return nil, err
	}
	if err := verifyHorizonMirrorCatalogSignature(rawCat, string(rawSig), keys); err != nil {
		return nil, err
	}
	var cat horizonMirrorCatalog
	if err := json.Unmarshal(rawCat, &cat); err != nil {
		return nil, err
	}
	return parseHorizonCatalogReleases(cat, primaryAsset, fallbackAsset, ep.testCatalogHost), nil
}

func (s *Service) horizonReleases(ctx context.Context, forceNetwork bool) ([]HorizonRelease, error) {
	ep := s.horizonEndpoints()
	primaryAsset, fallbackAsset, ok := horizonPlatformAssets(ep.goos, ep.goarch)
	if !ok {
		return nil, horizonErr(
			fmt.Sprintf("Horizon 暂不提供当前平台 (%s/%s) 的预编译版本", ep.goos, ep.goarch),
			fmt.Sprintf("Horizon does not provide prebuilt binaries for this platform (%s/%s)", ep.goos, ep.goarch),
		)
	}
	if !forceNetwork {
		s.horizonMu.Lock()
		if s.horizonCache != nil && time.Now().Before(s.horizonCache.expiresAt) {
			cached := slices.Clone(s.horizonCache.releases)
			s.horizonMu.Unlock()
			return cached, nil
		}
		s.horizonMu.Unlock()
	}

	headers := map[string]string{"Accept": "application/vnd.github+json"}
	var primaryRels []HorizonRelease
	var primaryErr error
	if ep.primaryAPIURL != "" {
		var raw []horizonGitHubRelease
		primaryErr = s.jsonRequest(ctx, "GET", ep.primaryAPIURL, nil, headers, &raw)
		if primaryErr == nil {
			primaryRels = parseHorizonReleases(raw, primaryAsset, fallbackAsset, ep.primaryDownloadBase)
		}
	}

	var catalogRels []HorizonRelease
	var catalogErr error
	if ep.catalogURL != "" {
		catalogRels, catalogErr = s.fetchHorizonMirrorCatalog(ctx, ep, primaryAsset, fallbackAsset)
	}

	releases := mergeHorizonReleaseLists(catalogRels, primaryRels)
	var fallbackErr error
	if len(releases) == 0 && ep.fallbackAPIURL != "" && ep.fallbackAPIURL != ep.primaryAPIURL {
		var raw []horizonGitHubRelease
		fallbackErr = s.jsonRequest(ctx, "GET", ep.fallbackAPIURL, nil, headers, &raw)
		if fallbackErr == nil {
			releases = parseHorizonReleases(raw, primaryAsset, fallbackAsset, ep.fallbackDownloadBase)
		}
	}

	if len(releases) == 0 {
		s.horizonMu.Lock()
		if s.horizonCache != nil && len(s.horizonCache.releases) > 0 {
			cached := slices.Clone(s.horizonCache.releases)
			s.horizonMu.Unlock()
			return cached, nil
		}
		s.horizonMu.Unlock()
		for _, err := range []error{primaryErr, catalogErr, fallbackErr} {
			if err != nil {
				return nil, err
			}
		}
		return nil, horizonErr("未找到当前平台可用的 Horizon 发布版本", "No Horizon release available for this platform")
	}
	s.resolveHorizonSDKGames(ctx, releases)
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	ttl := horizonReleasesCacheTTL
	for _, rel := range releases {
		if rel.HasSDKJSON && rel.Minecraft == "" {
			ttl = horizonIncompleteCacheTTL
			break
		}
	}
	s.horizonMu.Lock()
	s.horizonCache = &horizonReleaseCache{expiresAt: time.Now().Add(ttl), releases: slices.Clone(releases)}
	s.horizonMu.Unlock()
	return releases, nil
}

// Resolve each build's SDK independently within one metadata timeout.
func (s *Service) resolveHorizonSDKGames(ctx context.Context, releases []HorizonRelease) {
	sdkCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	workers := min(4, len(releases))
	var wg sync.WaitGroup
	for worker := range workers {
		wg.Go(func() {
			for i := worker; i < len(releases) && sdkCtx.Err() == nil; i += workers {
				if releases[i].HasSDKJSON {
					if game := s.fetchHorizonSDKGame(sdkCtx, releases[i]); game != "" {
						releases[i].Minecraft = game
					}
				}
			}
		})
	}
	wg.Wait()
}

func (s *Service) fetchHorizonSDKGame(ctx context.Context, rel HorizonRelease) string {
	sdkURL := rel.SDKURL
	if sdkURL == "" {
		base := rel.DownloadBase
		if base == "" {
			base = s.horizonEndpoints().primaryDownloadBase
		}
		sdkURL = horizonAssetURL(base, rel.ReleaseTag, "sdk.json")
	}
	b, err := s.fetchSmallBytes(ctx, sdkURL, 1<<20)
	if err != nil {
		return ""
	}
	if rel.SDKSHA256 != "" {
		sum := sha256.Sum256(b)
		if !strings.EqualFold(hex.EncodeToString(sum[:]), rel.SDKSHA256) {
			return ""
		}
	}
	var sdk struct {
		Build struct {
			Game string `json:"game"`
		} `json:"build"`
	}
	if json.Unmarshal(b, &sdk) != nil {
		return ""
	}
	return strings.TrimSpace(sdk.Build.Game)
}

// HorizonMinecraftVersion returns the latest build's game version, or an empty
// string when its metadata is unavailable.
func (s *Service) HorizonMinecraftVersion(ctx context.Context) string {
	if releases, err := s.horizonReleases(ctx, false); err == nil && len(releases) > 0 {
		return releases[0].Minecraft
	}
	return ""
}

// HorizonLoaderVersions derives both install choices from the same release list.
func (s *Service) HorizonLoaderVersions(ctx context.Context, mc string, refresh bool) (builds []string, latestMC string, err error) {
	releases, err := s.horizonReleases(ctx, refresh)
	if err != nil {
		return nil, "", err
	}
	builds = []string{}
	for _, rel := range releases {
		if mc == "" || rel.Minecraft == mc {
			builds = append(builds, rel.BuildID)
		}
	}
	return builds, releases[0].Minecraft, nil
}

func (s *Service) horizonSignedDigest(ctx context.Context, rel HorizonRelease) (string, error) {
	if rel.CatalogSigned && isValidHex64(rel.AssetSHA256) {
		return strings.ToLower(rel.AssetSHA256), nil
	}
	ep := s.horizonEndpoints()
	downloadBase := rel.DownloadBase
	if downloadBase == "" {
		downloadBase = ep.primaryDownloadBase
	}
	keys, err := horizonTrustedKeys(ep.releaseKeys)
	if err != nil {
		return "", err
	}
	signedTag := rel.ReleaseTag
	sigFile := horizonSigFile
	if rel.Nightly {
		parsed, ok := parseHorizonNightlyTitle(rel.Name)
		if !ok || parsed != rel.BuildID {
			return "", horizonErr(
				"Horizon Nightly 版本标题格式无效，无法验证签名",
				"Horizon Nightly release title does not match its signed build identity",
			)
		}
		signedTag = parsed
		sigFile = horizonSigV2File
	}
	sumsBytes, err := s.fetchSmallBytes(ctx, horizonAssetURL(downloadBase, rel.ReleaseTag, horizonSumsFile), 1<<20)
	if err != nil {
		return "", horizonErr(
			fmt.Sprintf("无法获取 Horizon %s 的校验清单 (SHA256SUMS)", rel.BuildID),
			fmt.Sprintf("Failed to fetch SHA256SUMS for Horizon %s", rel.BuildID),
		)
	}
	sigBytes, err := s.fetchSmallBytes(ctx, horizonAssetURL(downloadBase, rel.ReleaseTag, sigFile), 64<<10)
	if err != nil {
		return "", horizonErr(
			fmt.Sprintf("Horizon %s 缺少发布签名 (%s)，已中止安装", rel.BuildID, sigFile),
			fmt.Sprintf("Horizon %s is missing its release signature (%s); installation aborted", rel.BuildID, sigFile),
		)
	}
	if err := verifyHorizonReleaseSignature(signedTag, sumsBytes, string(sigBytes), keys); err != nil {
		return "", err
	}
	sums, err := parseHorizonSHA256SUMS(string(sumsBytes))
	if err != nil {
		return "", err
	}
	digest, ok := sums[rel.AssetName]
	if !ok {
		return "", horizonErr(
			fmt.Sprintf("Horizon 校验清单中未包含 %s", rel.AssetName),
			fmt.Sprintf("Horizon SHA256SUMS does not list %s", rel.AssetName),
		)
	}
	return digest, nil
}
