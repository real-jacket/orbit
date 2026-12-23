package scanner

import (
	"strings"
)

// Application Support folder names that Mole's cleanup never touches: the
// SYSTEM_CRITICAL_BUNDLES and DATA_PROTECTED_BUNDLES tables plus the patterns
// of should_protect_data. A `*` matches any run of characters.
// Ported from tw93/Mole V1.70.0 lib/core/app_protection_data.sh SYSTEM_CRITICAL_BUNDLES DATA_PROTECTED_BUNDLES
// Ported from tw93/Mole V1.70.0 lib/core/app_protection.sh should_protect_data
var moleProtectedGlobs = strings.Split(`com.apple.*
loginwindow
dock
systempreferences
finder
safari
org.cups.*
backgroundtaskmanagement*
keychain*
security*
bluetooth*
wifi*
network*
tcc
notification*
accessibility*
universalaccess*
hitoolbox*
*inputmethod*
*ime
textinput*
keyboard*
inputsource*
keylayout*
globalpreferences
org.pqrs.karabiner*
com.jetbrains.*
jetbrains*
com.microsoft.*
com.visualstudio.*
com.sublimetext.*
com.sublimehq.*
cursor
claude
chatgpt
com.openai.codex
codex
codex-runtimes
ollama
com.nssurge.*
com.v2ray.*
com.clash.*
clashx*
surge*
shadowrocket*
quantumult*
clash-*
clash.*
clash_*
*clash-verge*
clashverge*
com.docker.*
com.getpostman.*
com.insomnia.*
.globalpreferences
*-clash
*.inputmethod
*1dot1dot1dot1*
*aerial.saver*
*amnezia*
*backblaze*
*box.desktop*
*cloudflare*warp*
*dropbox*
*expressvpn*
*fliqlo*
*googledrive*
*hiddify*
*loon*
*mullvad*
*nekoray*
*nordvpn*
*onebox*
*onedrive*
*openvpn*
*privateinternetaccess*
*protonvpn*
*quantumult*
*shadowsocksx-ng*
*sing-box*
*surfshark*
*surge*
*tailscale*
*v2box*
*v2ray*
*windscribe*
*wireguard*
*zerotier*
abnerworks.typora
app.cotypist.cotypist
app.legcord.legcord
chat.openai.com.*
co.supertool.chatbox
com.1password.*
com.activity-indicator.app
com.adobe.*
com.affinitydesigner.*
com.affinityphoto.*
com.affinitypublisher.*
com.agilebits.*
com.airmail.*
com.airtable.airtable
com.alibaba.alilang.osx
com.alibaba.alilang3.osx.shipit
com.alibaba.alilangmgr.querynetworkinfo
com.alibaba.dingtalkmac
com.amazon.drive
com.amethyst.amethyst
com.anthropic.claude*
com.any.do.*
com.anydesk.*
com.apple.airport*
com.apple.backgroundtaskmanagement*
com.apple.bluetooth*
com.apple.characterpicker*
com.apple.cloudd*
com.apple.clouddocs*
com.apple.controlcenter*
com.apple.coreservices*
com.apple.frameworks*
com.apple.icloud*
com.apple.inputmethod.*
com.apple.inputsource*
com.apple.installer*
com.apple.keychain*
com.apple.loginitems*
com.apple.mediaanalysisd
com.apple.metadata*
com.apple.mobilesoftwareupdate*
com.apple.pressandhold*
com.apple.security*
com.apple.securityd*
com.apple.settings*
com.apple.sfl*
com.apple.sharedfilelist*
com.apple.softwareupdate*
com.apple.systempreferences*
com.apple.systemsettings*
com.apple.textinput*
com.apple.trustd*
*com.apple.visualintelligence*
com.apple.wifi*
com.asana.nativeapp
com.authy.*
com.autodesk.*
com.avid.mediacomposer*
com.axosoft.gitkraken
com.backblaze.*
com.baidu.inputmethod.*
com.bear-writer.*
com.binaryfruit.*
com.binarynights.forklift*
com.bitwarden.*
com.bjango.istatmenus*
com.blackmagic-design.*
com.blacktree.quicksilver
com.bohemiancoding.*
com.box.desktop*
com.bresink.system-toolkit.*
com.canva.canvadesktop
com.charlesproxy.*
com.cisco.webexmeetings
com.citrix.*
com.cleanshot.*
com.clickup.*
com.colliderli.iina
com.contextual.contexts
com.coteditor.coteditor
com.crowdstrike.*
com.culturedcode.*
com.cyberduck.cyberduck
com.daisydiskapp.*
com.dashlane.*
com.dayoneapp.*
com.dbeaver.*
com.dbvis.dbvisualizer
com.devmate.*
com.digidna.imazing*
com.displaylink.*
com.divamgupta.diffusionbee
com.divisiblebyzero.*
com.drawthings.drawthings
com.dropbox.*
com.droplr.droplr-mac
com.eggerapps.sequel-pro
com.evernote.evernote
com.exafunction.windsurf
com.fabfilter.*
com.fig.fig
com.figma.*
com.fork.fork
com.framerx.*
com.freemacsoft.appcleaner
com.fujitsu.pfu.scansnap*
com.gaosun.eul
com.getdropbox.*
com.getkap.*
com.getpaw.*
com.git-tower.tower*
com.gitfox.gitfox
com.github.githubdesktop
com.github.gitify
com.github.wez.wezterm
com.goodnotes.goodnotes
com.google.chrome_remote_desktop*
com.google.googledrive
com.google.keystone*
com.googlecode.iterm2
com.googlecode.rimeime.*
com.grandperspectiv.*
com.happenapps.quitter
com.hegenberg.*
com.hnc.discord
com.huggingface.huggingchat
com.hyper.hyper
com.ibm.spss.*
com.if.amphetamine
com.inkdrop.*
com.invisionapp.*
com.izotope.*
com.johncoates.aerial*
com.kap.kap
com.keepassx.*
com.knollsoft.hookshot
com.knollsoft.rectangle
com.koingdev.*
com.kolide.*
com.konghq.insomnia
com.lasersoft-imaging.*
com.lastpass.*
com.lightheadsw.caffeine
com.linear.linear
com.linearity.curve
com.linebreak.cloudapp
com.literatureandlatte.*
com.lmstudio.lmstudio
com.logmein.*
com.logseq.logseq
com.luckymarmot.paw
com.lwouis.alt-tab-macos
com.macitbetter.*
com.macpaw.*
com.macromates.textmate
com.manytricks.*
com.marginnote.marginnote*
com.mathworks.*
com.maxon.cinema4d
com.mediaatelier.menumeters
com.microsoft.onedrive*
com.microsoft.teams*
com.mizage.divvy
com.monday.desktop
com.mongodb.compass
com.monitorcontrol.*
com.native-instruments.*
com.navicat.*
com.nektony.*
com.netease.163music
com.noodlesoft.hazel
com.notion.id
com.obsidianapp.screenrecorder
com.ollama.ollama
com.omnigroup.omnidisksweeper
com.omnigroup.omnifocus*
com.omnigroup.omnioutliner*
com.onenote.mac
com.openai.chat*
com.orbstack.orbstack
com.paceap.*
com.paddle.paddle*
com.panic.nova
com.panic.transmit*
com.parallels.desktop.*
com.perplexity.perplexity
com.pgadmin.pgadmin4
com.pilotmoon.scroll-reverser
com.pixelmatorteam.*
com.pointum.hazeover
com.postbox-inc.postbox
com.postmanlabs.mac
com.principle.*
com.proxyman.*
com.qiuyuzhou.*
com.quicken.*
com.quora.poe.electron
com.raycast-x.*
com.raycast.*
com.readdle.smartemail-mac
com.realvnc.*
com.redis.redisinsight
com.reflect.reflectapp
com.reincubate.camo
com.ringcentral.ringcentral
com.roamresearch.*
com.runningwithcrayons.alfred
com.sas.*
com.sequel-ace.*
com.sequelpro.*
com.setapp.desktopclient
com.shirtpocket.*
com.sketchup.*
com.skype.skype
com.slack.slack
com.sogou.inputmethod.*
com.spotify.client
com.stairways.keyboardmaestro.*
com.stata.*
com.sublimemerge
com.surteesstudios.bartender
com.synology.*
com.tableausoftware.*
com.teamviewer.*
com.techsmith.camtasia*
com.techsmith.snagit*
com.telerik.fiddler
com.tencent.inputmethod.qqinput
com.tencent.qq
com.tencent.xinwechat
com.termius-dmg
com.ticktick.*
com.tinyapp.*
com.tinyspeck.slackmacgap
com.todesktop.*
com.todoist.*
com.torusknot.sourcetreenotmas
com.trello.trello
com.tunabellysoftware.*
com.typora.*
com.ulyssesapp.*
com.uranusjr.macdown
com.usebruno.app
com.utmapp.utm
com.vagrant.*
com.valentina-db.valentina-studio
com.visualstudio.code.*
com.vmware.fusion
com.wireguard.*
com.wolfram.*
com.xnipapp.xnip
com.yubico.*
com.zeplin.*
com.zerotier.*
dev.kdrag0n.macvirt
dev.orbstack.*
dev.warp.warp-stable
eu.exelban.stats
firefox
gemini
homebrew.mxcl.*
im.rime.*
io.alacritty
io.filezilla.filezilla
io.mpv
io.tailscale.*
izotope
lm studio
md.obsidian
mihomo*
net.cindori.sensei
net.kovidgoyal.kitty
net.matthewpalmer.vanilla
net.openvpn.*
net.shinyfrog.bear
net.telestream.screenflow*
net.whatsapp.whatsapp
notion.id
org.amnezia.*
org.chromium.chromoting*
org.keepassx.*
org.keepassxc.*
org.mozilla.*
org.rstudio.*
org.sparkle-project.sparkle*
org.telegram.desktop
org.videolan.vlc
org.virtualbox.app.virtualbox
org.xquartz.*
page.jan.jan
ru.keepcoder.telegram
sh.brew.*
tv.plex.player.desktop
us.zoom.updater*
us.zoom.xos
ws.agile.*`, "\n")

type moleProtectedIndex struct {
	exact        map[string]struct{}
	prefixByByte [256][]string
	suffixes     []string
	contains     []string
	complex      []string
}

var moleProtectedMatcher = func() moleProtectedIndex {
	idx := moleProtectedIndex{exact: make(map[string]struct{}, 256)}
	seenPrefix := map[string]struct{}{}
	seenSuffix := map[string]struct{}{}
	seenContains := map[string]struct{}{}
	seenComplex := map[string]struct{}{}
	var prefixes []string

	for _, raw := range moleProtectedGlobs {
		g := strings.ToLower(strings.TrimSpace(raw))
		if g == "" {
			continue
		}
		stars := strings.Count(g, "*")
		switch {
		case stars == 0:
			idx.exact[g] = struct{}{}
		case stars == 1 && strings.HasSuffix(g, "*"):
			p := g[:len(g)-1]
			if p == "" {
				continue
			}
			if _, ok := seenPrefix[p]; !ok {
				seenPrefix[p] = struct{}{}
				prefixes = append(prefixes, p)
				idx.prefixByByte[p[0]] = append(idx.prefixByByte[p[0]], p)
			}
		case stars == 1 && strings.HasPrefix(g, "*"):
			s := g[1:]
			if _, ok := seenSuffix[s]; !ok {
				seenSuffix[s] = struct{}{}
				idx.suffixes = append(idx.suffixes, s)
			}
		case stars == 2 && strings.HasPrefix(g, "*") && strings.HasSuffix(g, "*"):
			c := g[1 : len(g)-1]
			if _, ok := seenContains[c]; !ok {
				seenContains[c] = struct{}{}
				idx.contains = append(idx.contains, c)
			}
		default:
			if _, ok := seenComplex[g]; !ok {
				seenComplex[g] = struct{}{}
				idx.complex = append(idx.complex, g)
			}
		}
	}
	// Prune exact entries already covered by a prefix (e.g. com.apple.* covers 50+ com.apple.X entries).
	for k := range idx.exact {
		for _, p := range prefixes {
			if strings.HasPrefix(k, p) {
				delete(idx.exact, k)
				break
			}
		}
	}
	return idx
}()

func fastLowerASCII(s string) string {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c >= 'A' && c <= 'Z') || c >= 0x80 {
			return strings.ToLower(s)
		}
	}
	return s
}

// moleProtectedName is should_protect_data asked for the name and for its
// lowercase form, as Mole's Application Support pass does.
func moleProtectedName(name string) bool {
	if name == "" {
		return false
	}
	lower := fastLowerASCII(name)
	if _, ok := moleProtectedMatcher.exact[lower]; ok {
		return true
	}
	for _, p := range moleProtectedMatcher.prefixByByte[lower[0]] {
		if strings.HasPrefix(lower, p) {
			return true
		}
	}
	for _, s := range moleProtectedMatcher.suffixes {
		if strings.HasSuffix(lower, s) {
			return true
		}
	}
	for _, c := range moleProtectedMatcher.contains {
		if strings.Contains(lower, c) {
			return true
		}
	}
	for _, g := range moleProtectedMatcher.complex {
		if matchMoleGlob(g, lower) {
			return true
		}
	}
	return false
}

// Ported from tw93/Mole V1.70.0 lib/core/app_protection.sh is_critical_system_component
func isCriticalSystemComponent(name string) bool {
	lower := strings.ToLower(name)
	for _, word := range []string{"backgroundtaskmanagement", "loginitems", "systempreferences", "systemsettings", "settings",
		"preferences", "controlcenter", "biometrickit", "sfl", "tcc"} {
		if strings.Contains(lower, word) {
			return true
		}
	}
	return false
}
