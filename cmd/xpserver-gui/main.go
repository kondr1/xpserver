// Command xpserver-gui is the desktop window for the X-plore compatible server.
package main

import (
	"flag"
	"fmt"
	"image/color"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"gioui.org/app"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"github.com/kondr1/xpserver/xplore"
)

const maxLogLines = 500

type ui struct {
	win   *app.Window
	theme *material.Theme

	dir, pass, allow, port widget.Editor
	write                  widget.Bool
	toggle, browse         widget.Clickable
	picked                 chan string
	list                   widget.List

	lang  string
	tr    *texts
	langs widget.Enum

	addr      string // shown while running
	boundPort int
	err       string
	handler   *xplore.Server
	server    *http.Server

	mu      sync.Mutex
	lines   []string
	logFile *os.File
}

func main() {
	dir := flag.String("dir", "", "folder to share")
	allow := flag.String("allow", "", "comma separated client IPs to accept (empty: all)")
	start := flag.Bool("start", false, "start sharing immediately")
	flag.Parse()

	saved := loadSettings()
	if *dir == "" {
		*dir = saved.Dir
	}
	if *allow == "" {
		*allow = saved.Allow
	}
	u := &ui{win: new(app.Window), theme: material.NewTheme(), picked: make(chan string, 1)}
	u.logFile, _ = os.Create(dataFile("server.log"))
	for _, e := range []*widget.Editor{&u.dir, &u.pass, &u.allow, &u.port} {
		e.SingleLine = true
	}
	u.setLang(saved.Lang)
	u.pass.Mask = '•'
	u.dir.SetText(*dir)
	u.allow.SetText(*allow)
	u.port.SetText(saved.Port)
	u.list.Axis = layout.Vertical
	u.list.ScrollToEnd = true
	if *start {
		u.start()
	}
	go func() {
		u.win.Option(app.Title(u.tr.Title), app.Size(unit.Dp(640), unit.Dp(680)), app.MinSize(unit.Dp(420), unit.Dp(480)))
		err := u.loop()
		u.stop()
		if err != nil {
			log.Fatal(err)
		}
		os.Exit(0)
	}()
	app.Main()
}

func (u *ui) loop() error {
	var ops op.Ops
	for {
		switch e := u.win.Event().(type) {
		case app.DestroyEvent:
			return e.Err
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)
			if u.toggle.Clicked(gtx) {
				if u.server == nil {
					u.start()
				} else {
					u.stop()
				}
			}
			if u.langs.Update(gtx) {
				u.setLang(u.langs.Value)
				u.win.Option(app.Title(u.tr.Title))
				s := loadSettings()
				s.Lang = u.lang
				u.save(s)
			}
			if u.browse.Clicked(gtx) {
				title := u.tr.PickTitle
				go func() {
					if d := pickFolder(title); d != "" {
						select {
						case u.picked <- d:
							u.win.Invalidate()
						default:
						}
					}
				}()
			}
			select {
			case d := <-u.picked:
				if u.server == nil {
					u.dir.SetText(d)
				}
			default:
			}
			u.layout(gtx)
			e.Frame(gtx.Ops)
		}
	}
}

func (u *ui) setLang(code string) {
	u.lang, u.tr, u.langs.Value = code, translations[code], code
	u.err = "" // it was worded in the previous language
}

func (u *ui) save(s settings) {
	if err := s.save(); err != nil {
		u.logf(u.tr.LogNotSaved, err)
	}
}

func (u *ui) fail(msg string) { u.err = msg }

func (u *ui) status() string {
	switch {
	case u.err != "":
		return fmt.Sprintf(u.tr.Error, u.err)
	case u.server != nil:
		return fmt.Sprintf(u.tr.Running, u.addr, u.boundPort)
	}
	return u.tr.Stopped
}

func (u *ui) start() {
	dir := strings.Trim(strings.TrimSpace(u.dir.Text()), `"`)
	if dir == "" {
		u.fail(u.tr.NoFolder)
		return
	}
	port, err := strconv.Atoi(strings.TrimSpace(u.port.Text()))
	if err != nil || port < 1 || port > 65535 {
		u.fail(u.tr.BadPort)
		return
	}
	var ips []string
	for _, a := range strings.FieldsFunc(u.allow.Text(), func(r rune) bool { return r == ',' || r == ' ' || r == ';' }) {
		if net.ParseIP(a) == nil {
			u.fail(fmt.Sprintf(u.tr.BadIP, a))
			return
		}
		ips = append(ips, a)
	}
	h, err := xplore.New(xplore.Config{Dir: dir, Password: u.pass.Text(), AllowWrite: u.write.Value, AllowIPs: ips, Log: u.logf})
	if err != nil {
		u.fail(err.Error())
		return
	}
	l, err := net.Listen("tcp", ":"+strconv.Itoa(port))
	if err != nil {
		h.Close()
		u.fail(err.Error())
		return
	}
	u.handler = h
	u.server = &http.Server{Handler: h, ReadHeaderTimeout: 10 * time.Second}
	go u.server.Serve(l)
	u.save(settings{Dir: dir, Allow: u.allow.Text(), Port: strconv.Itoa(port), Lang: u.lang})
	all := strings.Join(xplore.LocalAddrs(), ", ")
	addr := xplore.MainAddr()
	if addr == "" {
		addr = all
	}
	u.logf(u.tr.LogStarted, port, all)
	u.addr, u.boundPort, u.err = addr, port, ""
}

func (u *ui) stop() {
	if u.server == nil {
		return
	}
	u.server.Close()
	u.handler.Close()
	u.server, u.handler = nil, nil
	u.err = ""
}

func (u *ui) logf(format string, args ...any) {
	line := time.Now().Format("15:04:05 ") + fmt.Sprintf(format, args...)
	u.mu.Lock()
	if u.logFile != nil {
		fmt.Fprintln(u.logFile, line)
	}
	u.lines = append(u.lines, line)
	if n := len(u.lines) - maxLogLines; n > 0 {
		u.lines = append([]string(nil), u.lines[n:]...)
	}
	u.mu.Unlock()
	u.win.Invalidate()
}

func (u *ui) layout(gtx layout.Context) layout.Dimensions {
	running := u.server != nil
	label := u.tr.Start
	if running {
		label = u.tr.Stop
	}
	setting := func(w layout.Widget) layout.FlexChild {
		return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if running { // settings apply on start, so lock them meanwhile
				gtx = gtx.Disabled()
			}
			return layout.Inset{Bottom: unit.Dp(10)}.Layout(gtx, w)
		})
	}
	return layout.UniformInset(unit.Dp(16)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				var items []layout.FlexChild
				for _, code := range languages {
					items = append(items, layout.Rigid(material.RadioButton(u.theme, &u.langs, code, translations[code].Name).Layout))
				}
				return layout.Inset{Bottom: unit.Dp(6)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{}.Layout(gtx, items...)
				})
			}),
			setting(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.End}.Layout(gtx,
					layout.Flexed(1, u.field(u.tr.Folder, u.tr.FolderHint, &u.dir)),
					layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
					layout.Rigid(material.Button(u.theme, &u.browse, u.tr.Browse).Layout),
				)
			}),
			setting(u.field(u.tr.Password, u.tr.PasswordHint, &u.pass)),
			setting(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{}.Layout(gtx,
					layout.Flexed(4, u.field(u.tr.Clients, u.tr.ClientsHint, &u.allow)),
					layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
					layout.Flexed(1, u.field(u.tr.Port, "1111", &u.port)),
				)
			}),
			setting(material.CheckBox(u.theme, &u.write, u.tr.AllowWrite).Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				return material.Button(u.theme, &u.toggle, label).Layout(gtx)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				l := material.Body1(u.theme, u.status())
				if u.err != "" {
					l.Color = color.NRGBA{R: 0xb0, G: 0x00, B: 0x20, A: 0xff}
				}
				return layout.Inset{Top: unit.Dp(12), Bottom: unit.Dp(8)}.Layout(gtx, l.Layout)
			}),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				u.mu.Lock()
				lines := append([]string(nil), u.lines...)
				u.mu.Unlock()
				return material.List(u.theme, &u.list).Layout(gtx, len(lines), func(gtx layout.Context, i int) layout.Dimensions {
					return material.Caption(u.theme, lines[i]).Layout(gtx)
				})
			}),
		)
	})
}

func (u *ui) field(title, hint string, e *widget.Editor) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(material.Caption(u.theme, title).Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				border := widget.Border{Color: color.NRGBA{A: 0x60}, CornerRadius: unit.Dp(4), Width: unit.Dp(1)}
				return border.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.UniformInset(unit.Dp(8)).Layout(gtx, material.Editor(u.theme, e, hint).Layout)
				})
			}),
		)
	}
}
