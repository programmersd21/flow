package ui

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net"
	"os"
	"strings"
	"time"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"

	"github.com/programmersd21/flow/internal/animate"
	"github.com/programmersd21/flow/internal/collector"
	"github.com/programmersd21/flow/internal/config"
	"github.com/programmersd21/flow/internal/history"
	"github.com/programmersd21/flow/internal/ping"
	"github.com/programmersd21/flow/internal/ports"
	"github.com/programmersd21/flow/internal/processes"
	"github.com/programmersd21/flow/internal/render"
	"github.com/programmersd21/flow/internal/sampler"
	"github.com/programmersd21/flow/internal/theme"
)

type tickMsg struct{}

type sampleMsg struct {
	sampler.Sample
	gen uint64
}

type sampleRestartMsg struct{ gen uint64 }

type processesMsg struct {
	list    []processes.Info
	partial bool
	gen     uint64
	err     error
}

type portsLoadedMsg struct {
	gen    uint64
	result ports.Result
	err    error
}

type portsTickMsg struct {
	gen uint64
}

type pingMsg struct {
	latency time.Duration
	ok      bool
	timeout bool

	gen uint64
}

type ifaceDetailMsg struct {
	name   string
	detail *collector.InterfaceDetail
	err    error
}

type ifaceListMsg struct {
	all []string
	gen uint64
	err error
}

var appVersion = "dev"

func SetVersion(v string) {
	if v != "" {
		appVersion = v
	}
}

type DisplayFilter int

const (
	DisplayBoth DisplayFilter = iota
	DisplayDownOnly
	DisplayUpOnly
)

const (
	slopeWindow         = 6
	resetConfirmTimeout = 2 * time.Second
)

var timeWindows = []int{60, 300, 900, 3600, 86400}

type ViewMode int

const (
	ViewHero ViewMode = iota
	ViewCompact
	ViewMini
	ViewTiny
)

type UnitMode int

const (
	UnitAuto UnitMode = iota
	UnitKB
	UnitMB
	UnitGB
)

type rateState struct {
	dispDown, dispUp float64

	animDown, animUp float64

	velDown, velUp float64

	rollingMaxDown, rollingMaxUp float64

	ceilDown, ceilUp float64

	samplePulse, downPulse, upPulse float64

	lastSample  time.Time
	pingLatency time.Duration
	pingFailed  bool
	pingTimeout bool
}

type overlayState struct {
	help           bool
	helpScroll     int
	processes      bool
	themes         bool
	themeIndex     int
	themeBefore    string
	iface          bool
	ifaceDetail    *collector.InterfaceDetail
	settings       bool
	settingsIdx    int
	procScroll     int
	procErr        error
	ifaceScroll    int
	ports          bool
	portsScroll    int
	portsFilter    string
	portsFiltering bool
	portsSort      ports.SortMode
	portsResult    ports.Result
	portsErr       error
	portsLoading   bool
	portsInFlight  bool
	portsGen       uint64
	portsUpdatedAt time.Time
	portsAnimUntil time.Time
	portsCancel    context.CancelFunc
	toast          string
	toastAt        time.Time
}

type ifaceState struct {
	all  []string
	idx  int
	name string
}

func newIfaceState(all []string, name string) ifaceState {
	idx := -1
	for i, iface := range all {
		if iface == name {
			idx = i
			break
		}
	}
	return ifaceState{all: all, idx: idx, name: name}
}

func (s *ifaceState) setList(all []string) {
	if len(all) == 0 {
		return
	}
	s.all = all
	s.idx = -1
	for i, iface := range all {
		if iface == s.name {
			s.idx = i
			return
		}
	}
}

func (s *ifaceState) setCurrent(name string) {
	s.name = name
	s.idx = -1
	for i, iface := range s.all {
		if iface == name {
			s.idx = i
			return
		}
	}
}

type Model struct {
	keys KeyMap
	cfg  config.Config

	baseCfg config.Config

	smp         *sampler.Sampler
	samplerCtx  context.CancelFunc
	samplerDone chan struct{}
	samplerGen  uint64

	lastDownTotal uint64
	lastUpTotal   uint64

	rates rateState
	over  overlayState
	iface ifaceState

	downHist *history.Ring
	upHist   *history.Ring

	downHistSlow   *history.Ring
	upHistSlow     *history.Ring
	lastSlowPush   time.Time
	tracker        *history.Tracker
	procs          []processes.Info
	portsCollector ports.Collector

	viewMode      ViewMode
	unitMode      UnitMode
	displayFilter DisplayFilter
	bitsMode      bool
	paused        bool
	hideChrome    bool

	width, height   int
	refreshInterval time.Duration

	resetConfirm   bool
	resetConfirmAt time.Time
	err            error
	pingIdx        int

	pingGen uint64

	pingDisabled bool
	procGen      uint64
	ifaceGen     uint64

	procLoading bool
	procPartial bool

	initialCfg config.Config
	themeDirty bool

	windowSecs  int
	windowIdx   int
	scaleMode   int
	showGrid    bool
	noAnim      bool
	altScreen   bool
	glyphSet    render.GlyphSet
	colorCap    render.ColorCap
	launchStart time.Time
	launchDone  bool

	nowOverride time.Time
}

const slowHistCap = 90000

func New(
	cfg config.Config,
	smp *sampler.Sampler,
	ifaces []string,
	initialIface string,
	cancelFn context.CancelFunc,
	forced ViewMode,
) Model {
	histCap := cfg.History * 4
	if histCap < 60 {
		histCap = 60
	}

	if histCap < 36000 {
		histCap = 36000
	}

	if histCap > 1<<20 {
		histCap = 1 << 20
	}

	var unitMode UnitMode
	switch strings.ToLower(cfg.Unit) {
	case "kb":
		unitMode = UnitKB
	case "mb":
		unitMode = UnitMB
	case "gb":
		unitMode = UnitGB
	default:
		unitMode = UnitAuto
	}

	theme.SetTheme(cfg.Theme)

	noAnim := !cfg.AnimationsEnabled() || os.Getenv("FLOW_REDUCE_MOTION") == "1"

	glyphSet := render.ParseGlyphSet(cfg.UI.Glyphs)
	if os.Getenv("FLOW_GLYPHS") != "" {
		glyphSet = render.ParseGlyphSet(os.Getenv("FLOW_GLYPHS"))
	}
	colorCap := render.DetectColorCap(cfg.NoColor)

	now := time.Now()
	return Model{
		keys:            DefaultKeyMap(),
		glyphSet:        glyphSet,
		colorCap:        colorCap,
		cfg:             cfg,
		baseCfg:         cfg,
		initialCfg:      cfg,
		smp:             smp,
		samplerCtx:      cancelFn,
		samplerDone:     make(chan struct{}),
		iface:           newIfaceState(ifaces, initialIface),
		downHist:        history.New(histCap),
		upHist:          history.New(histCap),
		downHistSlow:    history.New(slowHistCap),
		upHistSlow:      history.New(slowHistCap),
		tracker:         loadTracker(cfg.HistoryEnabled()),
		portsCollector:  ports.NewSystemCollector(),
		unitMode:        unitMode,
		viewMode:        forced,
		bitsMode:        cfg.Bits,
		refreshInterval: cfg.RefreshDuration(),
		rates:           rateState{lastSample: now, samplePulse: 1.0},
		windowSecs:      cfg.WindowSeconds(),
		scaleMode:       cfg.ScaleMode(),
		showGrid:        cfg.GridlinesEnabled(),
		noAnim:          noAnim,
		launchStart:     now,
		launchDone:      noAnim || !cfg.LaunchAnimationEnabled(),
	}
}

func (m Model) Init() tea.Cmd {
	cmds := []tea.Cmd{waitForSample(m.smp.Out, m.samplerDone, m.samplerGen), tick(), m.refreshProcesses(), m.refreshInterfaces()}
	if m.pingTarget() != "" {

		cmds = append(cmds, m.quickPing())
	}
	return tea.Batch(cmds...)
}

func (m Model) quickPing() tea.Cmd {
	target := m.probeTarget()
	if target == "" {
		return nil
	}
	gen := m.pingGen
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		latency, err := ping.MeasureContext(ctx, target, 2*time.Second)
		if err != nil {
			return pingMsg{ok: false, timeout: isTimeoutErr(err), gen: gen}
		}
		return pingMsg{latency: latency, ok: true, gen: gen}
	}
}

func (m Model) pingTarget() string {
	if m.pingDisabled {
		return ""
	}
	targets := m.cfg.LatencyTargets()
	if len(targets) == 0 {
		return ""
	}
	return targets[0]
}

func (m Model) probeTarget() string {
	if m.pingDisabled {
		return ""
	}
	targets := m.cfg.LatencyTargets()
	if len(targets) == 0 {
		return ""
	}
	return targets[m.pingIdx%len(targets)]
}

func isTimeoutErr(err error) bool {
	var ne net.Error
	if errors.As(err, &ne) && ne.Timeout() {
		return true
	}
	return errors.Is(err, context.DeadlineExceeded)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.KeyMsg:
		return m.handleKey(msg)

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.clampScrolls()
		return m, nil

	case tickMsg:
		if m.noAnim {

			m.rates.samplePulse = 0
			m.rates.downPulse = 0
			m.rates.upPulse = 0
			m.rates.animDown = m.rates.dispDown
			m.rates.animUp = m.rates.dispUp
			m.rates.velDown = 0
			m.rates.velUp = 0
		} else {
			m.rates.samplePulse = math.Max(0, m.rates.samplePulse-0.15)
			m.rates.downPulse = math.Max(0, m.rates.downPulse-0.1)
			m.rates.upPulse = math.Max(0, m.rates.upPulse-0.1)
			m.rates.animDown = snapIfClose(animate.Spring(m.rates.animDown, m.rates.dispDown, &m.rates.velDown, 0.13), m.rates.dispDown, &m.rates.velDown)
			m.rates.animUp = snapIfClose(animate.Spring(m.rates.animUp, m.rates.dispUp, &m.rates.velUp, 0.13), m.rates.dispUp, &m.rates.velUp)
		}
		if m.resetConfirm && time.Since(m.resetConfirmAt) > resetConfirmTimeout {
			m.resetConfirm = false
		}
		if !m.launchDone && time.Since(m.launchStart) > 700*time.Millisecond {
			m.launchDone = true
		}
		if m.over.toast != "" && time.Since(m.over.toastAt) > 1500*time.Millisecond {
			m.over.toast = ""
		}
		return m, tick()

	case ifaceDetailMsg:
		if msg.name != "" && msg.name != m.iface.name {

			if m.over.iface && m.iface.name != "" && m.iface.name != "auto" {
				return m, refreshIfaceDetails(m.iface.name)
			}
			return m, nil
		}
		if msg.err != nil {

			m.over.iface = false
			m.over.ifaceDetail = nil
			m.over.toast = ifaceDetailToast(msg.name, msg.err)
			m.over.toastAt = time.Now()
		} else {
			m.over.ifaceDetail = msg.detail
		}
		return m, nil

	case ifaceListMsg:
		if msg.gen != m.ifaceGen {
			return m, nil
		}
		if msg.err == nil {
			m.iface.setList(msg.all)
		}
		return m, nil

	case processesMsg:
		if msg.gen != m.procGen {
			return m, nil
		}
		m.procLoading = false
		m.over.procErr = msg.err
		m.procPartial = msg.partial
		if msg.err == nil || len(msg.list) > 0 {
			m.procs = msg.list
		}
		return m, nil

	case portsLoadedMsg:
		if msg.gen != m.over.portsGen || !m.over.ports {
			return m, nil
		}
		m.over.portsInFlight = false
		m.over.portsLoading = false
		m.over.portsErr = msg.err
		if msg.err == nil || len(msg.result.Entries) > 0 {

			m.over.portsResult = msg.result
			m.over.portsUpdatedAt = time.Now()
		}
		return m, nil

	case portsTickMsg:
		if !m.over.ports || msg.gen != m.over.portsGen {
			return m, nil
		}
		var cmds []tea.Cmd
		if !m.over.portsInFlight {
			cmds = append(cmds, m.startPortsRefresh())
		}
		cmds = append(cmds, portsTick(m.over.portsGen))
		return m, tea.Batch(cmds...)

	case sampleRestartMsg:

		return m, waitForSample(m.smp.Out, m.samplerDone, m.samplerGen)

	case pingMsg:
		if msg.gen != m.pingGen || m.probeTarget() == "" {

			return m, nil
		}
		m.rates.pingLatency = msg.latency
		m.rates.pingFailed = !msg.ok
		m.rates.pingTimeout = msg.timeout
		m.pingIdx++
		return m, m.pingTick()

	case sampleMsg:
		if msg.gen != m.samplerGen {

			return m, waitForSample(m.smp.Out, m.samplerDone, m.samplerGen)
		}
		if msg.Err != nil {
			m.err = msg.Err
			m.over.toast = sampleErrorToast(m.iface.name, msg.Err)
			m.over.toastAt = time.Now()
			return m, waitForSample(m.smp.Out, m.samplerDone, m.samplerGen)
		}
		m.err = nil

		msg.DownBps = finiteOr0(msg.DownBps)
		msg.UpBps = finiteOr0(msg.UpBps)

		downBytes := cumulativeDelta(msg.DownTotal, m.lastDownTotal)
		upBytes := cumulativeDelta(msg.UpTotal, m.lastUpTotal)
		m.lastDownTotal = msg.DownTotal
		m.lastUpTotal = msg.UpTotal

		newDownPeak := msg.DownBps > m.tracker.PeakDown
		newUpPeak := msg.UpBps > m.tracker.PeakUp
		m.tracker.RecordBytesFor(msg.Interface, msg.DownBps, msg.UpBps, downBytes, upBytes)

		if !m.paused {
			if !m.noAnim {
				m.rates.samplePulse = 1.0
				if newDownPeak {
					m.rates.downPulse = 1.0
				}
				if newUpPeak {
					m.rates.upPulse = 1.0
				}
			}
			m.rates.lastSample = time.Now()

			m.rates.dispDown = msg.DownBps
			m.rates.dispUp = msg.UpBps
			m.downHist.Push(msg.DownBps)
			m.upHist.Push(msg.UpBps)
			if m.downHistSlow != nil && (m.lastSlowPush.IsZero() || msg.At.Sub(m.lastSlowPush) >= time.Second) {
				m.downHistSlow.Push(msg.DownBps)
				m.upHistSlow.Push(msg.UpBps)
				m.lastSlowPush = msg.At
			}
			m.updateRollingMax(msg.DownBps, msg.UpBps)
			m.rates.ceilDown = stabilizeCeiling(m.rates.ceilDown, graphScale(m.windowedHist(true), msg.DownBps))
			m.rates.ceilUp = stabilizeCeiling(m.rates.ceilUp, graphScale(m.windowedHist(false), msg.UpBps))
			m.iface.setCurrent(msg.Interface)
		}
		return m, waitForSample(m.smp.Out, m.samplerDone, m.samplerGen)
	}

	return m, nil
}

func isSpaceKey(msg tea.KeyMsg) bool {
	return msg.Key().Code == tea.KeySpace
}

func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {

	if msg.String() == "ctrl+c" {
		m.shutdownSampler()
		if m.tracker != nil && m.cfg.HistoryEnabled() {
			if err := m.tracker.Save(); err != nil {
				m.err = fmt.Errorf("history: could not save daily totals: %w", err)
			}
		}
		return m, tea.Quit
	}
	if key.Matches(msg, m.keys.Chrome) {
		m.hideChrome = !m.hideChrome
		return m, nil
	}

	if m.over.settings {
		items := settingsItems()
		switch {
		case msg.String() == "esc", msg.String() == "q", key.Matches(msg, m.keys.Settings):
			m.over.settings = false
		case key.Matches(msg, m.keys.ScrollUp):
			m.over.settingsIdx = (m.over.settingsIdx - 1 + len(items)) % len(items)
		case key.Matches(msg, m.keys.ScrollDown):
			m.over.settingsIdx = (m.over.settingsIdx + 1) % len(items)
		case msg.String() == "enter", isSpaceKey(msg):
			return m, m.toggleSetting(m.over.settingsIdx)
		}
		return m, nil
	}

	if !m.launchDone {
		m.launchDone = true
	}

	if m.over.themes {
		switch msg.String() {
		case "esc", "q":
			theme.SetTheme(m.over.themeBefore)
			m.over.themes = false
			return m, nil
		case "up", "k":
			themes := theme.ListThemes()
			m.over.themeIndex = (m.over.themeIndex - 1 + len(themes)) % len(themes)
			theme.SetTheme(themes[m.over.themeIndex].Name)
			return m, nil
		case "down", "j":
			themes := theme.ListThemes()
			m.over.themeIndex = (m.over.themeIndex + 1) % len(themes)
			theme.SetTheme(themes[m.over.themeIndex].Name)
			return m, nil
		case "enter":
			themes := theme.ListThemes()
			selectedTheme := themes[m.over.themeIndex].Name
			m.cfg.Theme = selectedTheme
			m.themeDirty = true
			if err := config.Save(m.saveConfig()); err != nil {
				m.over.toast = "theme not saved: " + err.Error()
				m.over.toastAt = time.Now()
			}
			m.over.themes = false
			return m, nil
		}
		return m, nil
	}

	if m.over.help {
		if isSpaceKey(msg) {
			m.over.helpScroll += 5
			m.clampScrolls()
			return m, nil
		}
		switch msg.String() {
		case "esc", "?", "q":
			m.over.help = false
			m.over.helpScroll = 0
			return m, nil
		case "up", "k":
			if m.over.helpScroll > 0 {
				m.over.helpScroll--
			}
			return m, nil
		case "down", "j":
			m.over.helpScroll++
			m.clampScrolls()
			return m, nil
		case "pgup":
			m.over.helpScroll -= 5
			if m.over.helpScroll < 0 {
				m.over.helpScroll = 0
			}
			return m, nil
		case "pgdown":
			m.over.helpScroll += 5
			m.clampScrolls()
			return m, nil
		case "home":
			m.over.helpScroll = 0
			return m, nil
		case "end":
			m.over.helpScroll = helpMaxStart(m)
			return m, nil
		}

		return m, nil
	}

	if m.over.ports {
		if m.over.portsFiltering {
			switch msg.String() {
			case "esc", "enter":
				m.over.portsFiltering = false
				return m, nil
			case "backspace":
				runes := []rune(m.over.portsFilter)
				if len(runes) > 0 {
					m.over.portsFilter = string(runes[:len(runes)-1])
					m.over.portsScroll = 0
				}
				return m, nil
			default:
				if text := msg.Key().Text; text != "" {
					m.over.portsFilter += text
					m.over.portsScroll = 0
				} else if isSpaceKey(msg) {
					m.over.portsFilter += " "
					m.over.portsScroll = 0
				}
				return m, nil
			}
		}

		switch {
		case msg.String() == "esc", msg.String() == "q", key.Matches(msg, m.keys.OpenPorts):
			m.closePortsOverlay()
			return m, nil
		case msg.String() == "/":
			m.over.portsFiltering = true
			return m, nil
		case msg.String() == "s":
			m.over.portsSort = m.over.portsSort.Next()
			m.over.portsScroll = 0
			return m, nil
		case key.Matches(msg, m.keys.Reset):
			if !m.over.portsInFlight {
				return m, m.startPortsRefresh()
			}
			return m, nil
		case key.Matches(msg, m.keys.ScrollUp):
			m.over.portsScroll = max(0, m.over.portsScroll-1)
			return m, nil
		case key.Matches(msg, m.keys.ScrollDown):
			m.over.portsScroll++
			m.clampScrolls()
			return m, nil
		}
		return m, nil
	}

	if m.over.processes || m.over.iface {
		switch {
		case msg.String() == "esc", msg.String() == "q":
			m.over.processes = false
			m.over.iface = false
			return m, nil
		case key.Matches(msg, m.keys.ScrollUp):
			if m.over.processes {
				m.over.procScroll = max(0, m.over.procScroll-1)
			} else {
				m.over.ifaceScroll = max(0, m.over.ifaceScroll-1)
			}
			return m, nil
		case key.Matches(msg, m.keys.ScrollDown):
			if m.over.processes {
				m.over.procScroll++
			} else {
				m.over.ifaceScroll++
			}
			m.clampScrolls()
			return m, nil
		case m.over.processes && msg.String() == "r":
			m.over.procErr = nil
			m.procGen++
			m.procLoading = true
			return m, m.refreshProcesses()
		case m.over.iface && msg.String() == "r":
			return m, refreshIfaceDetails(m.iface.name)
		default:
			return m, nil
		}
	}

	if key.Matches(msg, m.keys.Esc) {
		if m.resetConfirm {
			m.resetConfirm = false
			return m, nil
		}
	}

	switch {
	case key.Matches(msg, m.keys.Quit):
		m.shutdownSampler()
		if m.tracker != nil && m.cfg.HistoryEnabled() {
			if err := m.tracker.Save(); err != nil {
				m.err = fmt.Errorf("history: could not save daily totals: %w", err)
			}
		}
		return m, tea.Quit

	case key.Matches(msg, m.keys.Help):

		m.over.help = true
		m.over.helpScroll = 0

	case key.Matches(msg, m.keys.Mode):
		m.viewMode = nextDisplayMode(m.viewMode)

	case msg.String() == "1":
		m.viewMode = ViewHero

	case msg.String() == "2":
		m.viewMode = ViewCompact

	case msg.String() == "3":
		m.viewMode = ViewMini

	case key.Matches(msg, m.keys.Settings):
		m.over.settings = true

	case key.Matches(msg, m.keys.Processes):
		m.over.processes = true
		m.over.procScroll = 0
		m.over.procErr = nil
		m.procGen++
		m.procLoading = true
		return m, m.refreshProcesses()

	case key.Matches(msg, m.keys.OpenPorts):
		m.over.ports = true
		m.over.portsScroll = 0
		m.over.portsFilter = ""
		m.over.portsFiltering = false
		m.over.portsErr = nil
		m.over.portsLoading = true
		m.over.portsGen++
		return m, tea.Batch(m.startPortsRefresh(), portsTick(m.over.portsGen))

	case key.Matches(msg, m.keys.Pause):
		m.paused = !m.paused

	case key.Matches(msg, m.keys.Reset):
		if m.over.toast != "" && time.Since(m.over.toastAt) > resetConfirmTimeout {

			m.over.toast = ""
		}
		if m.resetConfirm {
			m.tracker.ResetPeaks()
			m.tracker.TodayDown = 0
			m.tracker.TodayUp = 0
			m.tracker.ByInterface = map[string]history.InterfaceTotals{}
			m.rates.rollingMaxDown = 0
			m.rates.rollingMaxUp = 0
			m.rates.ceilDown = 0
			m.rates.ceilUp = 0
			m.rates.dispDown = 0
			m.rates.dispUp = 0
			m.downHist.Reset()
			m.upHist.Reset()
			if m.downHistSlow != nil {
				m.downHistSlow.Reset()
				m.upHistSlow.Reset()
			}
			m.rates.downPulse = 0
			m.rates.upPulse = 0
			m.resetConfirm = false
		} else {
			m.resetConfirm = true
			m.resetConfirmAt = time.Now()
			m.over.toast = "press r again to reset peaks & totals"
			m.over.toastAt = time.Now()
		}

	case key.Matches(msg, m.keys.Unit):
		m.unitMode = (m.unitMode + 1) % 4

	case key.Matches(msg, m.keys.InterfaceInfo):
		m.over.iface = true
		m.over.ifaceScroll = 0
		m.over.ifaceDetail = nil
		m.ifaceGen++
		return m, tea.Batch(refreshIfaceDetails(m.iface.name), m.refreshInterfaces())

	case key.Matches(msg, m.keys.Interface):
		m.over.ifaceDetail = nil
		if len(m.iface.all) <= 1 {
			m.over.iface = true
			m.ifaceGen++
			return m, tea.Batch(refreshIfaceDetails(m.iface.name), m.refreshInterfaces())
		}
		m.iface.idx = (m.iface.idx + 1) % len(m.iface.all)
		newIface := m.iface.all[m.iface.idx]
		m.iface.name = newIface
		m.rates.dispDown = 0
		m.rates.dispUp = 0
		m.rates.rollingMaxDown = 0
		m.rates.rollingMaxUp = 0
		m.rates.ceilDown = 0
		m.rates.ceilUp = 0
		m.downHist = history.New(m.downHist.Cap())
		m.upHist = history.New(m.upHist.Cap())
		m.downHistSlow = history.New(slowHistCap)
		m.upHistSlow = history.New(slowHistCap)
		m.lastSlowPush = time.Time{}
		m.restartSampler(newIface)
		m.ifaceGen++
		return m, m.refreshInterfaces()

	case key.Matches(msg, m.keys.Bits):
		m.bitsMode = !m.bitsMode

	case key.Matches(msg, m.keys.Display):
		m.displayFilter = (m.displayFilter + 1) % 3

	case key.Matches(msg, m.keys.Window):
		m.windowIdx = (m.windowIdx + 1) % len(timeWindows)
		m.windowSecs = timeWindows[m.windowIdx]
		m.rates.ceilDown = 0
		m.rates.ceilUp = 0

	case key.Matches(msg, m.keys.Snapshot):
		if path, err := m.exportSnapshot(); err == nil {
			m.over.toast = "saved " + path
			m.over.toastAt = time.Now()
		} else {
			m.over.toast = "export failed"
			m.over.toastAt = time.Now()
		}

	case key.Matches(msg, m.keys.Scale):
		m.scaleMode = (m.scaleMode + 1) % 3
		m.over.toast = "scale: " + scaleModeName(m.scaleMode)
		m.over.toastAt = time.Now()

	case key.Matches(msg, m.keys.Grid):
		m.showGrid = !m.showGrid
		m.over.toast = "gridlines: " + onOff(m.showGrid)
		m.over.toastAt = time.Now()

	case key.Matches(msg, m.keys.Faster), msg.String() == "+", msg.String() == "=", msg.String() == "kp+":
		m.adjustRefreshInterval(true)
		return m, nil

	case key.Matches(msg, m.keys.Slower), msg.String() == "-", msg.String() == "_", msg.String() == "kp-":
		m.adjustRefreshInterval(false)
		return m, nil

	case key.Matches(msg, m.keys.Themes):
		theme.ReloadCustomThemes()
		m.over.themes = true
		m.over.themeBefore = m.cfg.Theme
		themes := theme.ListThemes()
		m.over.themeIndex = 0
		for i, t := range themes {
			if t.Name == m.cfg.Theme {
				m.over.themeIndex = i
				break
			}
		}
	case key.Matches(msg, m.keys.Repo):
		m.openLink("https://github.com/programmersd21/flow")

	case key.Matches(msg, m.keys.Issues):
		m.openLink("https://github.com/programmersd21/flow/issues")

	case key.Matches(msg, m.keys.Discussions):
		m.openLink("https://github.com/programmersd21/flow/discussions")

	case key.Matches(msg, m.keys.Donate):
		m.openLink("https://github.com/sponsors/programmersd21")

	default:
	}

	return m, nil
}

func nextDisplayMode(mode ViewMode) ViewMode {
	switch mode {
	case ViewHero:
		return ViewCompact
	case ViewCompact:
		return ViewMini
	default:
		return ViewHero
	}
}

func (m *Model) adjustRefreshInterval(faster bool) {
	intervals := []time.Duration{
		25 * time.Millisecond,
		50 * time.Millisecond,
		100 * time.Millisecond,
		150 * time.Millisecond,
		250 * time.Millisecond,
		500 * time.Millisecond,
		750 * time.Millisecond,
		1 * time.Second,
		2 * time.Second,
		3 * time.Second,
		5 * time.Second,
		10 * time.Second,
	}

	idx := -1
	minDiff := time.Duration(1<<63 - 1)
	for i, d := range intervals {
		diff := m.refreshInterval - d
		if diff < 0 {
			diff = -diff
		}
		if diff < minDiff {
			minDiff = diff
			idx = i
		}
	}

	if faster {
		if idx > 0 {
			idx--
		}
	} else {
		if idx < len(intervals)-1 {
			idx++
		}
	}

	newInterval := intervals[idx]
	if newInterval != m.refreshInterval {
		m.refreshInterval = newInterval
		m.restartSampler(m.iface.name)
	}
}

func (m *Model) shutdownSampler() {
	if m.samplerCtx != nil {
		m.samplerCtx()
		m.samplerCtx = nil
	}
	if m.samplerDone != nil {
		close(m.samplerDone)
		m.samplerDone = nil
	}
}

func (m *Model) clampScrolls() {
	m.over.helpScroll = clampScroll(m.over.helpScroll, helpMaxStart(*m))
	m.over.procScroll = clampScroll(m.over.procScroll, procMaxStart(*m))
	m.over.ifaceScroll = clampScroll(m.over.ifaceScroll, ifaceMaxStart(*m))
	m.over.portsScroll = clampScroll(m.over.portsScroll, portsMaxStart(*m))
}

func clampScroll(v, maxStart int) int {
	if v < 0 {
		return 0
	}
	if v > maxStart {
		return maxStart
	}
	return v
}

func (m *Model) restartSampler(iface string) {
	if m.samplerCtx != nil {
		m.samplerCtx()
	}
	if m.samplerDone != nil {
		close(m.samplerDone)
	}
	m.samplerDone = make(chan struct{})
	m.samplerGen++
	ctx, cancel := context.WithCancel(context.Background())
	m.samplerCtx = cancel
	m.smp = sampler.New(collector.New(iface), m.refreshInterval)
	go m.smp.Run(ctx)
}

func (m Model) View() tea.View {
	v := tea.NewView(m.render())
	v.AltScreen = m.altScreen
	return v
}

func (m Model) render() string {

	if m.over.settings {
		return renderSettings(m)
	}
	if m.over.themes {
		return renderThemes(m)
	}
	if m.over.help {
		return renderHelp(m)
	}
	if m.over.processes {
		return renderProcesses(m)
	}
	if m.over.ports {
		return renderPorts(m)
	}
	if m.over.iface {
		return renderIfaceDetails(m)
	}

	mode, lines := pickViewModeAndContent(m)
	if mode == ViewTiny {
		return renderTiny(m)
	}

	content := strings.Join(lines, "\n")

	termW := m.width
	if termW <= 0 {
		termW = 80
	}
	termH := m.height
	if termH <= 0 {
		termH = 24
	}

	framed := centerFrame(content, termW, termH)

	return framed
}

func (m *Model) updateRollingMax(down, up float64) {
	const decay = 0.995
	m.rates.rollingMaxDown *= decay
	m.rates.rollingMaxUp *= decay
	if down > m.rates.rollingMaxDown {
		m.rates.rollingMaxDown = down
	}
	if up > m.rates.rollingMaxUp {
		m.rates.rollingMaxUp = up
	}
}

func (m Model) FormatBps(bps float64) string {
	return FormatBpsExt(bps, m.unitMode, m.bitsMode)
}

func FormatBpsExt(bps float64, unit UnitMode, bits bool) string {
	if bps < 0 || math.IsNaN(bps) || math.IsInf(bps, 0) {
		bps = 0
	}
	if bits {
		bps = bps * 8
	}
	suffix := "B/s"
	if bits {
		suffix = "b/s"
	}

	switch unit {
	case UnitKB:
		unitName := "KB/s"
		if bits {
			unitName = "Kb/s"
		}
		return fmt.Sprintf("%.1f %s", bps/1024, unitName)
	case UnitMB:
		unitName := "MB/s"
		if bits {
			unitName = "Mb/s"
		}
		return fmt.Sprintf("%.1f %s", bps/1_048_576, unitName)
	case UnitGB:
		unitName := "GB/s"
		if bits {
			unitName = "Gb/s"
		}
		return fmt.Sprintf("%.3f %s", bps/1_073_741_824, unitName)
	default:
		switch {
		case bps >= 1_073_741_824:
			unitName := "GB/s"
			if bits {
				unitName = "Gb/s"
			}
			return fmt.Sprintf("%.2f %s", bps/1_073_741_824, unitName)
		case bps >= 1_048_576:
			unitName := "MB/s"
			if bits {
				unitName = "Mb/s"
			}
			return fmt.Sprintf("%.1f %s", bps/1_048_576, unitName)
		case bps >= 1024:
			unitName := "KB/s"
			if bits {
				unitName = "Kb/s"
			}
			return fmt.Sprintf("%.0f %s", bps/1024, unitName)
		default:
			return fmt.Sprintf("%.0f %s", bps, suffix)
		}
	}
}

func cumulativeDelta(current, previous uint64) uint64 {
	if current < previous {
		return current
	}
	return current - previous
}

func waitForSample(ch <-chan sampler.Sample, done <-chan struct{}, gen uint64) tea.Cmd {
	return func() tea.Msg {
		select {
		case s, ok := <-ch:
			if !ok {

				return sampleRestartMsg{gen: gen}
			}
			return sampleMsg{Sample: s, gen: gen}
		case <-done:
			return sampleRestartMsg{gen: gen}
		}
	}
}

func finiteOr0(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
		return 0
	}
	return v
}

func snapIfClose(anim, target float64, vel *float64) float64 {
	tol := math.Max(1, 0.005*math.Abs(target))
	if math.Abs(anim-target) <= tol {
		if vel != nil {
			*vel = 0
		}
		return target
	}
	return anim
}

func tick() tea.Cmd {
	return tea.Tick(130*time.Millisecond, func(time.Time) tea.Msg {
		return tickMsg{}
	})
}

func (m Model) pingTick() tea.Cmd {
	target := m.probeTarget()
	if target == "" {
		return nil
	}
	gen := m.pingGen
	return tea.Tick(5*time.Second, func(time.Time) tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		latency, err := ping.MeasureContext(ctx, target, 2*time.Second)
		if err != nil {
			return pingMsg{ok: false, timeout: isTimeoutErr(err), gen: gen}
		}
		return pingMsg{latency: latency, ok: true, gen: gen}
	})
}

func (m Model) Err() error {
	return m.err
}

func (m Model) windowedSamples(r *history.Ring) []float64 {
	if r == nil {
		return nil
	}
	s := r.Slice()
	if len(s) == 0 {
		return s
	}

	perSec := float64(time.Second) / float64(m.refreshInterval)
	if perSec < 1 {
		perSec = 1
	}
	want := int(float64(m.windowSecs) * perSec)
	if want > 0 && len(s) > want {
		s = s[len(s)-want:]
	}
	return s
}

func (m Model) windowedHist(down bool) []float64 {
	if m.windowSecs > 3600 {
		r := m.upHistSlow
		if down {
			r = m.downHistSlow
		}
		if r == nil {
			return nil
		}
		s := r.Slice()
		if len(s) > m.windowSecs {
			s = s[len(s)-m.windowSecs:]
		}
		return s
	}
	if down {
		return m.windowedSamples(m.downHist)
	}
	return m.windowedSamples(m.upHist)
}

func (m Model) WithAltScreen(on bool) Model {
	m.altScreen = on
	return m
}

func (m Model) WithPersistConfig(cfg config.Config) Model {
	m.baseCfg = cfg
	return m
}

func (m Model) saveConfig() config.Config {
	out := m.baseCfg
	init := m.initialCfg
	if m.themeDirty || m.cfg.Theme != init.Theme {
		out.Theme = m.cfg.Theme
	}
	if !boolPtrEqual(m.cfg.UI.DigitShading, init.UI.DigitShading) {
		out.UI.DigitShading = m.cfg.UI.DigitShading
	}
	if !boolPtrEqual(m.cfg.UI.Gradient, init.UI.Gradient) {
		out.UI.Gradient = m.cfg.UI.Gradient
	}
	if !boolPtrEqual(m.cfg.UI.Animations, init.UI.Animations) {
		out.UI.Animations = m.cfg.UI.Animations
	}
	if !boolPtrEqual(m.cfg.Graph.Gridlines, init.Graph.Gridlines) {
		out.Graph.Gridlines = m.cfg.Graph.Gridlines
	}
	if m.cfg.Bits != init.Bits {
		out.Bits = m.cfg.Bits
	}
	if m.cfg.NoAnim != init.NoAnim {
		out.NoAnim = m.cfg.NoAnim
	}
	if m.cfg.Latency.Enabled != init.Latency.Enabled {
		out.Latency.Enabled = m.cfg.Latency.Enabled
	}
	return out
}

func boolPtrEqual(a, b *bool) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

func (m Model) WithWindow(w string) Model {
	secs := map[string]int{"1m": 60, "5m": 300, "15m": 900, "1h": 3600, "24h": 86400}
	if s, ok := secs[w]; ok {
		m.windowSecs = s
		for i, tw := range timeWindows {
			if tw == s {
				m.windowIdx = i
				break
			}
		}
	}
	return m
}

func (m *Model) openLink(url string) {
	if err := openURL(url); err != nil {
		m.over.toast = "could not open browser"
		m.over.toastAt = time.Now()
	}
}

func (m Model) refreshProcesses() tea.Cmd {
	gen := m.procGen
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
		defer cancel()
		res, err := processes.ListContext(ctx)
		return processesMsg{list: res.Infos, partial: res.PermissionLimited, gen: gen, err: err}
	}
}

func refreshIfaceDetails(ifaceName string) tea.Cmd {
	return func() tea.Msg {
		detail, err := collector.InterfaceDetails(ifaceName)
		if err != nil {
			return ifaceDetailMsg{name: ifaceName, err: err}
		}
		return ifaceDetailMsg{name: ifaceName, detail: detail}
	}
}

func (m Model) refreshInterfaces() tea.Cmd {
	gen := m.ifaceGen
	return func() tea.Msg {
		all, err := collector.Interfaces()
		return ifaceListMsg{all: all, gen: gen, err: err}
	}
}

const portsRefreshInterval = 5 * time.Second

func (m *Model) startPortsRefresh() tea.Cmd {
	if m.over.portsCancel != nil {
		m.over.portsCancel()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	m.over.portsCancel = cancel
	m.over.portsInFlight = true
	m.over.portsAnimUntil = time.Now().Add(3 * time.Second)
	gen := m.over.portsGen
	col := m.portsCollector
	if col == nil {
		col = ports.NewSystemCollector()
	}
	return func() tea.Msg {
		defer cancel()
		res, err := col.Collect(ctx)
		return portsLoadedMsg{gen: gen, result: res, err: err}
	}
}

func (m *Model) closePortsOverlay() {
	m.over.ports = false
	m.over.portsFiltering = false
	m.over.portsInFlight = false
	m.over.portsGen++
	if m.over.portsCancel != nil {
		m.over.portsCancel()
		m.over.portsCancel = nil
	}
}

func portsTick(gen uint64) tea.Cmd {
	return tea.Tick(portsRefreshInterval, func(time.Time) tea.Msg {
		return portsTickMsg{gen: gen}
	})
}

func loadTracker(enabled bool) *history.Tracker {
	t := history.NewTracker()
	if enabled {
		if err := t.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
			fmt.Fprintf(os.Stderr, "flow: history: could not load daily totals; preserving the stats file: %v\n", err)
		}
	}
	return t
}

func sampleErrorToast(iface string, err error) string {
	msg := strings.ToLower(err.Error())
	switch {
	case strings.Contains(msg, "not found"), strings.Contains(msg, "no such"):
		if iface != "" {
			return iface + " not found; press i to switch"
		}
		return "interface not found; press i to switch"
	case strings.Contains(msg, "permission"), strings.Contains(msg, "access denied"),
		strings.Contains(msg, "operation not permitted"):
		return "permission denied reading interface; retrying"
	default:
		return "interface read failed; retrying"
	}
}

func ifaceDetailToast(iface string, err error) string {
	msg := strings.ToLower(err.Error())
	label := iface
	if label == "" {
		label = "interface"
	}
	switch {
	case strings.Contains(msg, "not found"), strings.Contains(msg, "no such"):
		return label + " details unavailable: interface not found; press i to switch"
	case strings.Contains(msg, "permission"), strings.Contains(msg, "access denied"),
		strings.Contains(msg, "operation not permitted"):
		return "insufficient permissions to read " + label + " details"
	case strings.Contains(msg, "not supported"), strings.Contains(msg, "not implemented"):
		return "interface details are not supported on this platform"
	}
	return label + " details unavailable"
}
