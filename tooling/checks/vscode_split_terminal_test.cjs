const { test } = require('node:test')
const assert = require('node:assert/strict')
const fs = require('node:fs')
const vm = require('node:vm')
const path = require('node:path')
const installer = path.join(__dirname, '../../assets/payload/packages/macros/vscode/split_terminal.sh')
function load() {
  const source = fs.existsSync(installer) ? fs.readFileSync(installer, 'utf8').split("<<'TB_EXTENSION'\n")[1]?.split('\nTB_EXTENSION')[0] : ''
  const sandbox = { module: { exports: {} }, require, process, setTimeout, Buffer }
  vm.runInNewContext(source || '', sandbox)
  return sandbox.module.exports
}
test('packages the extension icon', () => {
  const source = fs.readFileSync(installer, 'utf8')
  const manifest = JSON.parse(source.split("<<'TB_PACKAGE'\n")[1].split('\nTB_PACKAGE')[0])
  assert.equal(manifest.icon, 'icon.png')
  const encoded = source.split("<<'TB_ICON'\n")[1]?.split('\nTB_ICON')[0]
  assert.ok(encoded)
  assert.deepEqual(Buffer.from(encoded, 'base64'), fs.readFileSync(path.join(path.dirname(installer), 'icon.png')))
})
test('chooses workspace roots and rejects remote folders', async () => {
  const { workspaceRoot } = load()
  assert.equal(typeof workspaceRoot, 'function')
  const messages = []
  const folder = name => ({ name, uri: { scheme: 'file', fsPath: '/projects/' + name } })
  let picked = 0
  const api = { env: {}, workspace: { getConfiguration: () => ({ get: () => config.percent || 100 / 3 }), workspaceFolders: [folder('one')] }, window: {
    showWarningMessage: m => messages.push(m), showWorkspaceFolderPick: async () => { picked++; return folder('two') }
  } }
  assert.equal(await workspaceRoot(api), '/projects/one')
  api.workspace.workspaceFolders.push(folder('two'))
  assert.equal(await workspaceRoot(api), '/projects/two')
  assert.equal(picked, 1)
  api.window.showWorkspaceFolderPick = async () => undefined
  assert.equal(await workspaceRoot(api), undefined)
  api.workspace.workspaceFolders = []
  assert.equal(await workspaceRoot(api), undefined)
  api.workspace.workspaceFolders = [folder('one')]
  api.env.remoteName = 'ssh-remote'
  assert.equal(await workspaceRoot(api), undefined)
  delete api.env.remoteName
  api.workspace.workspaceFolders[0].uri.scheme = 'vscode-remote'
  assert.equal(await workspaceRoot(api), undefined)
  assert.equal(messages.length, 3)
})
test('splits monitor and workarea intersections including negative origins', () => {
  const { splitArea } = load()
  assert.equal(typeof splitArea, 'function')
  assert.deepEqual(JSON.parse(JSON.stringify(splitArea({ x: -1920, y: 0, width: 1920, height: 1080 }, { x: -1920, y: 32, width: 3840, height: 1048 }))), {
    code: { x: -1920, y: 32, width: 1280, height: 1048 }, terminal: { x: -640, y: 32, width: 640, height: 1048 }
  })
  assert.throws(() => splitArea({ x: 0, y: 0, width: 10, height: 10 }, { x: 20, y: 0, width: 10, height: 10 }))
  assert.deepEqual(JSON.parse(JSON.stringify(splitArea({ x: -1920, y: 0, width: 1920, height: 1080 }, { x: -1920, y: 32, width: 3840, height: 1048 }, 'Left'))), {
    terminal: { x: -1920, y: 32, width: 640, height: 1048 }, code: { x: -1280, y: 32, width: 1280, height: 1048 }
  })
  assert.equal(splitArea({ x: 0, y: 0, width: 1000, height: 800 }, { x: 0, y: 0, width: 1000, height: 800 }, 'Left', 40).terminal.width, 400)
})

function runtime(config = {}) {
  const { createCommand } = load()
  const calls = []
  const errors = []
  const launches = []
  let time = 0
  let lists = 0
  let stateReads = 0
  let pairPolls = 0
  const boxes = {}
  const maxed = new Set()
  const ignored = {}
  const picks = []
  const api = { env: {}, workspace: { getConfiguration: () => ({ get: key => key === 'smart' ? (config.smart ?? false) : (config.percent || 100 / 3) }), workspaceFolders: [{ uri: { scheme: 'file', fsPath: "/tmp/project with ' quotes;$()" } }] }, window: { showErrorMessage: message => errors.push(message), showQuickPick: async choices => { picks.push(choices); return config.side === 'cancel' ? undefined : config.side || 'Right' } } }
  const execFile = async (command, args, options) => {
    calls.push([command, [...args]])
    assert.equal(options.timeout, 3000)
    if (config.missing === command) throw Object.assign(new Error('missing'), { code: 'ENOENT' })
    let stdout = ''
    if (command === 'xdotool') {
      if (args[0] === 'getactivewindow') stdout = '100'
      if (args[0] === 'getwindowgeometry') {
        const id = args.at(-1)
        stdout = `WINDOW=${id}\nX=-1920\nY=0\nWIDTH=1920\nHEIGHT=1080\nSCREEN=0`
      }
      if (args[0] === 'getwindowname') stdout = config.wrongTitle ? 'other terminal' : 'tb-split-unique'
    }
    if (command === 'xprop') {
      if (args.includes('WM_CLASS')) stdout = config.wmClass || (config.wrongFocus ? 'WM_CLASS(STRING) = "kitty", "kitty"' : 'WM_CLASS(STRING) = "code", "Code"')
      if (args.includes('_NET_CURRENT_DESKTOP')) stdout = '_NET_CURRENT_DESKTOP(CARDINAL) = 1'
      if (args.includes('_NET_WORKAREA')) stdout = '_NET_WORKAREA(CARDINAL) = -1920, 0, 3840, 1080, -1920, 32, 3840, 1002'
      if (args.includes('_NET_FRAME_EXTENTS')) stdout = (config.noExtents || (config.gtkDecorations && args.includes('100'))) ? '_NET_FRAME_EXTENTS: not found.' : '_NET_FRAME_EXTENTS(CARDINAL) = 2, 2, 30, 2'
      if (args.includes('_GTK_FRAME_EXTENTS') && config.gtkDecorations) stdout = '_GTK_FRAME_EXTENTS(CARDINAL) = 16, 16, 10, 32'
      if (args.includes('_NET_WM_STATE')) {
        stdout = '_NET_WM_STATE(ATOM) = '
        if (args.includes('0x000000c8') && maxed.has('0x000000c8')) stdout += '_NET_WM_STATE_MAXIMIZED_VERT, _NET_WM_STATE_MAXIMIZED_HORZ'
        if (config.stuckMaximized || (config.maximized && stateReads++ === 0)) stdout += '_NET_WM_STATE_MAXIMIZED_VERT, _NET_WM_STATE_MAXIMIZED_HORZ'
      }
    }
    if (command === 'xwininfo') {
      const id = args[1]
      const box = boxes[id] || (id === '100' ? [-1920, 0, 1920, 1080] : [0, 0, 640, 480])
      // xwininfo reports the client area.
      stdout = `  Absolute upper-left X:  ${box[0]}\n  Absolute upper-left Y:  ${box[1]}\n  Width: ${box[2]}\n  Height: ${box[3]}`
    }
    if (command === 'xrandr' && args[0] === '--listactivemonitors') stdout = 'Monitors: 2\n 0: +DP1 1920/509x1080/286-1920+0 DP1\n 1: +*DP2 1920/509x1080/286+0+0 DP2'
    if (command === 'wmctrl' && args[0] === '-l') {
      lists++
      if (!config.timeout && lists > (config.delay || 0)) stdout = '0x000000c8 1 host tb-split-unique'
    }
    if (command === 'wmctrl' && args.at(-1) === 'add,maximized_vert,maximized_horz' && args[1] === '0x000000c8') {
      if (!config.maxBox) throw new Error('probe unavailable')
      maxed.add(args[1])
      const [x, y, w, h] = config.maxBox
      boxes[args[1]] = [x + 2, y + 30, w - 4, h - 32]
    }
    if (command === 'wmctrl' && args.at(-1) === 'remove,maximized_vert,maximized_horz') maxed.delete(args[1])
    if (command === 'wmctrl' && args.includes('-e')) {
      const [, , , w, h] = args.at(-1).split(',').map(Number)
      const [, x, y] = args.at(-1).split(',').map(Number)
      if ((ignored[args[1]] = (ignored[args[1]] || 0) + 1) > (config.ignoreFirst || 0)) boxes[args[1]] = (config.gtkDecorations && args[1] === '100') ? [x, y, w, h] : [x + 2, y + 30, w, h]
    }
    if (command === 'wmctrl' && args.includes('-b')) {
      assert.ok(args.at(-1).split(',').length <= 3, 'wmctrl supports at most two state properties per call')
    }
    if (command === 'gdbus') {
      if (args.includes('org.freedesktop.DBus.NameHasOwner')) stdout = config.noBus ? '(false,)' : '(true,)'
      if (args.some(a => a.endsWith('.Pair')) && config.pairError) throw new Error(config.pairError)
      if (args.some(a => a.endsWith('.FocusedWindow'))) {
        if (config.oldExtension) throw new Error('GDBus.Error:org.freedesktop.DBus.Error.UnknownMethod: No such method')
        stdout = `('17', '${config.waylandClass || 'code'}', '42')`
      }
      if (args.some(a => a.endsWith('.PairLaunched'))) {
        pairPolls++
        stdout = !config.timeout && pairPolls > (config.delay || 0) ? '(true,)' : '(false,)'
      }
    }
    return { stdout }
  }
  const spawn = (command, args, options) => {
    launches.push({ command, args, options })
    return { pid: 4242, on(event, listener) { if (config.launchError && event === 'error') listener(new Error('launch denied')) }, unref() {} }
  }
  const command = createCommand(api, { execFile, spawn, env: { XDG_SESSION_TYPE: config.wayland ? 'wayland' : 'x11', ...(config.wayland ? { WAYLAND_DISPLAY: 'wayland-0' } : { DISPLAY: ':1' }), ...(config.gnome ? { XDG_CURRENT_DESKTOP: 'ubuntu:GNOME' } : {}) }, platform: config.platform || 'linux', now: () => time, sleep: async ms => { time += ms }, uuid: () => 'unique' })
  return { command, calls, errors, launches, picks }
}

test('cancelling side choice launches nothing', async () => {
  const fixture = runtime({ side: 'cancel' })
  await fixture.command()
  assert.equal(fixture.picks.length, 1)
  assert.deepEqual(fixture.launches, [])
  assert.deepEqual(fixture.calls, [])
})

test('launches safely, waits for restoration, tiles usable space and focuses terminal', async () => {
  const fixture = runtime({ maximized: true, delay: 2 })
  await fixture.command()
  assert.deepEqual(fixture.errors, [])
  assert.equal(fixture.launches.length, 1)
  const launch = fixture.launches[0]
  assert.equal(launch.command, 'x-terminal-emulator')
  assert.equal(JSON.stringify(launch.args), '["-T","tb-split-unique"]')
  assert.equal(launch.options.cwd, "/tmp/project with ' quotes;$()")
  assert.equal(launch.options.shell, undefined)
  assert.deepEqual(fixture.calls.filter(([name, args]) => name === 'wmctrl' && args.includes('-e')), [
    ['wmctrl', ['-ir', '0x000000c8', '-e', '0,-1860,60,400,300']],
    ['wmctrl', ['-ir', '0x000000c8', '-e', '0,-640,32,636,970']],
    ['wmctrl', ['-ir', '100', '-e', '0,-1920,32,1276,970']]
  ])
  assert.deepEqual(fixture.calls.at(-1), ['xdotool', ['windowactivate', '--sync', '0x000000c8']])
})

test('places terminal in the left third when selected', async () => {
  const fixture = runtime({ side: 'Left' })
  await fixture.command()
  assert.deepEqual(fixture.errors, [])
  assert.equal(fixture.picks.length, 1)
  assert.deepEqual(fixture.calls.filter(([name, args]) => name === 'wmctrl' && args.includes('-e')).slice(-2), [
    ['wmctrl', ['-ir', '0x000000c8', '-e', '0,-1920,32,636,970']],
    ['wmctrl', ['-ir', '100', '-e', '0,-1280,32,1276,970']]
  ])
})

test('re-applies the layout when the window manager reverts the first resize', async () => {
  const fixture = runtime({ ignoreFirst: 2 })
  await fixture.command()
  assert.deepEqual(fixture.errors, [])
  const moves = fixture.calls.filter(([name, args]) => name === 'wmctrl' && args.includes('-e') && args[1] === '100')
  assert.ok(moves.length >= 3)
})

test('reports an error when a window never accepts its size', async () => {
  const fixture = runtime({ ignoreFirst: 99 })
  await fixture.command()
  assert.match(fixture.errors[0], /did not accept the window layout/)
})

test('measures the real work area of the VS Code monitor by maximizing the terminal', async () => {
  const fixture = runtime({ maxBox: [-1920, 0, 1920, 1034] })
  await fixture.command()
  assert.deepEqual(fixture.errors, [])
  const moves = fixture.calls.filter(([name, args]) => name === 'wmctrl' && args.includes('-e') && args[1] === '100')
  assert.equal(moves.at(-1)[1].at(-1), '0,-1920,0,1276,1002')
})

test('startup timeout, wrong title, launch error and missing tools leave Code unchanged', async () => {
  for (const config of [{ timeout: true }, { wrongTitle: true }, { launchError: true }, { missing: 'wmctrl' }, { missing: 'xdotool' }, { missing: 'xrandr' }, { missing: 'xprop' }, { wrongFocus: true }, { platform: 'win32' }]) {
    const fixture = runtime(config)
    await fixture.command()
    assert.equal(fixture.errors.length, 1, JSON.stringify(config))
    assert.equal(fixture.calls.filter(([, args]) => args.includes('-ir')).length, 0)
    if (config.missing) assert.equal(fixture.launches.length, 0)
  }
})

test('ignores concurrent invocation and permits a fresh terminal after completion', async () => {
  const fixture = runtime()
  await Promise.all([fixture.command(), fixture.command()])
  assert.equal(fixture.launches.length, 1)
  assert.deepEqual(fixture.errors, [])
  await fixture.command()
  assert.equal(fixture.launches.length, 2)
})


test('terminal placement failures leave VS Code unchanged', async () => {
  for (const config of [{ noExtents: true }, { stuckMaximized: true }]) {
    const fixture = runtime(config)
    await fixture.command()
    assert.equal(fixture.errors.length, 1)
    assert.equal(fixture.calls.filter(([, args]) => args.includes('-ir') && args.includes('100')).length, 0)
    assert.equal(fixture.calls.filter(([, args]) => args[0] === 'windowactivate').length, 0)
  }
})

test('workarea intersection preserves positive monitor offsets and bottom panels', () => {
  const { splitArea } = load()
  assert.equal(JSON.stringify(splitArea({ x: 1920, y: 100, width: 1920, height: 1080 }, { x: 0, y: 32, width: 3840, height: 1100 })), JSON.stringify({
    code: { x: 1920, y: 100, width: 1280, height: 1032 }, terminal: { x: 3200, y: 100, width: 640, height: 1032 }
  }))
})


test('accepts the reverse-domain WM_CLASS reported by the installed VS Code', async () => {
  const fixture = runtime({ wmClass: 'WM_CLASS(STRING) = "com.microsoft.vscode", "com.microsoft.VSCode"' })
  await fixture.command()
  assert.deepEqual(fixture.errors, [])
  assert.equal(fixture.launches.length, 1)
  assert.deepEqual(fixture.calls.at(-1), ['xdotool', ['windowactivate', '--sync', '0x000000c8']])
})


test('accounts for GTK client-side shadows when Code has no server frame', async () => {
  const fixture = runtime({ wmClass: 'WM_CLASS(STRING) = "com.microsoft.vscode", "com.microsoft.VSCode"', gtkDecorations: true })
  await fixture.command()
  assert.deepEqual(fixture.errors, [])
  assert.deepEqual(fixture.calls.filter(([name, args]) => name === 'wmctrl' && args.includes('-e')), [
    ['wmctrl', ['-ir', '0x000000c8', '-e', '0,-1860,60,400,300']],
    ['wmctrl', ['-ir', '0x000000c8', '-e', '0,-640,32,636,970']],
    ['wmctrl', ['-ir', '100', '-e', '0,-1936,22,1312,1044']]
  ])
})


test('renames the identified terminal to the project directory name', async () => {
  const fixture = runtime()
  await fixture.command()
  assert.deepEqual(fixture.errors, [])
  const rename = fixture.calls.findIndex(([name, args]) => name === 'wmctrl' && args.includes('-T'))
  const identity = fixture.calls.findIndex(([name, args]) => name === 'xdotool' && args[0] === 'getwindowname')
  assert.ok(rename > identity && identity >= 0, 'rename must follow unique-window identification')
  assert.deepEqual(fixture.calls[rename], ['wmctrl', ['-ir', '0x000000c8', '-T', "project with ' quotes;$()"]])
})

async function loadGeometry() {
  const source = fs.readFileSync(installer, 'utf8').split("<<'TB_GNOME_GEOMETRY'\n")[1]?.split('\nTB_GNOME_GEOMETRY')[0]
  assert.ok(source, 'TB_GNOME_GEOMETRY heredoc is missing')
  return import('data:text/javascript;base64,' + Buffer.from(source).toString('base64'))
}
const rect = (x, y, width, height) => ({ x, y, width, height })

test('splitPair gives the terminal its percentage on the chosen side of a work area', async () => {
  const { splitPair } = await loadGeometry()
  assert.deepEqual(splitPair(rect(0, 0, 1920, 1080), 'Right', 100 / 3), { code: rect(0, 0, 1280, 1080), terminal: rect(1280, 0, 640, 1080) })
  assert.deepEqual(splitPair(rect(1920, 27, 1920, 1053), 'Left', 40), { code: rect(2688, 27, 1152, 1053), terminal: rect(1920, 27, 768, 1053) })
})

test('followResize keeps the shared edge and the other outer edge', async () => {
  const { followResize } = await loadGeometry()
  const base = { code: rect(0, 0, 1280, 1080), terminal: rect(1280, 0, 640, 1080) }
  assert.deepEqual(followResize({ ...base, terminal: rect(1000, 0, 920, 1080) }, 'terminal', 100).code, rect(0, 0, 1000, 1080))
  assert.deepEqual(followResize({ ...base, code: rect(0, 0, 1500, 1080) }, 'code', 100).terminal, rect(1500, 0, 420, 1080))
  assert.deepEqual(followResize({ ...base, code: rect(100, 0, 1180, 1080) }, 'code', 100).terminal, rect(1280, 0, 640, 1080))
  assert.deepEqual(followResize({ ...base, code: rect(0, 0, 1280, 900) }, 'code', 100).terminal, rect(1280, 0, 640, 900))
})

test('followResize refuses to make the other window narrower than the minimum', async () => {
  const { followResize } = await loadGeometry()
  assert.equal(followResize({ code: rect(0, 0, 1850, 1080), terminal: rect(1280, 0, 640, 1080) }, 'code', 100), null)
})

test('isAdjacent accepts touching windows within tolerance and rejects gaps or no vertical overlap', async () => {
  const { isAdjacent } = await loadGeometry()
  assert.equal(isAdjacent({ code: rect(0, 0, 1280, 1080), terminal: rect(1280, 0, 640, 1080) }, 2), true)
  assert.equal(isAdjacent({ code: rect(0, 0, 1280, 1080), terminal: rect(1330, 0, 590, 1080) }, 2), false)
  assert.equal(isAdjacent({ code: rect(0, 0, 1280, 1080), terminal: rect(1282, 0, 638, 1080) }, 2), true)
  assert.equal(isAdjacent({ code: rect(0, 0, 1280, 500), terminal: rect(1280, 600, 640, 480) }, 2), false)
})

test('packages a GNOME extension pinned to shell 46 and installs it', () => {
  const source = fs.readFileSync(installer, 'utf8')
  const metadata = JSON.parse(source.split("<<'TB_GNOME_METADATA'\n")[1]?.split('\nTB_GNOME_METADATA')[0])
  assert.equal(metadata.uuid, 'terminal-beside@matheusfs-dev')
  assert.deepEqual(metadata['shell-version'], ['46'])
  assert.ok(source.includes('.local/share/gnome-shell/extensions/terminal-beside@matheusfs-dev'))
  assert.ok(source.includes('gnome-extensions enable terminal-beside@matheusfs-dev'))
  assert.ok(source.split("<<'TB_GNOME_EXTENSION'\n")[1]?.includes("import { splitPair, followResize, isAdjacent, EchoFilter } from './pairGeometry.js'"))
})

test('GNOME extension stays enabled while the screen is locked so pairs survive a lock', () => {
  const source = fs.readFileSync(installer, 'utf8')
  const metadata = JSON.parse(source.split("<<'TB_GNOME_METADATA'\n")[1]?.split('\nTB_GNOME_METADATA')[0])
  // GNOME disables extensions on the lock screen unless they declare unlock-dialog. disable() unlinks every pair.
  assert.deepEqual(metadata['session-modes'], ['user', 'unlock-dialog'])
})

const PAIR_ARGS = ['call', '--session', '--dest', 'dev.matheusfs.TerminalBeside', '--object-path', '/dev/matheusfs/TerminalBeside', '--method', 'dev.matheusfs.TerminalBeside.Pair']
const usedWmctrlPlacement = calls => calls.some(([c, a]) => c === 'wmctrl' && a.includes('-e'))

test('hexId normalises decimal and padded hex window ids', () => {
  const { hexId } = load()
  assert.equal(hexId('100'), '0x64')
  assert.equal(hexId('0x000000c8'), '0xc8')
})

test('contributes a boolean smart setting that defaults to true', () => {
  const source = fs.readFileSync(installer, 'utf8')
  const manifest = JSON.parse(source.split("<<'TB_PACKAGE'\n")[1].split('\nTB_PACKAGE')[0])
  const smart = manifest.contributes.configuration.properties['terminalBeside.smart']
  assert.equal(smart.type, 'boolean')
  assert.equal(smart.default, true)
})

test('smart on pairs through gdbus and skips wmctrl placement', async () => {
  const fixture = runtime({ smart: true })
  await fixture.command()
  assert.deepEqual(fixture.errors, [])
  assert.ok(fixture.calls.some(([c, a]) => c === 'gdbus' && JSON.stringify(a) === JSON.stringify([...PAIR_ARGS, '0x64', '0xc8', 'Right', '33.333333333333336'])))
  assert.equal(usedWmctrlPlacement(fixture.calls), false)
  assert.equal(fixture.calls.some(([c]) => c === 'xrandr' || c === 'xwininfo'), false)
  assert.deepEqual(fixture.calls.at(-1), ['xdotool', ['windowactivate', '--sync', '0x000000c8']])
})

test('smart on without the GNOME extension shows an error and launches nothing', async () => {
  const fixture = runtime({ smart: true, noBus: true })
  await fixture.command()
  assert.equal(fixture.launches.length, 0)
  assert.equal(fixture.errors.length, 1)
  assert.match(fixture.errors[0], /GNOME extension/)
  assert.match(fixture.errors[0], /terminalBeside\.smart/)
  assert.equal(usedWmctrlPlacement(fixture.calls), false)
})

test('smart on shows the D-Bus failure message and moves nothing', async () => {
  const fixture = runtime({ smart: true, pairError: 'Could not find both windows' })
  await fixture.command()
  assert.equal(fixture.errors.length, 1)
  assert.match(fixture.errors[0], /Could not find both windows/)
  assert.equal(usedWmctrlPlacement(fixture.calls), false)
})

test('smart off keeps the wmctrl placement and never calls gdbus', async () => {
  const fixture = runtime({ smart: false })
  await fixture.command()
  assert.equal(usedWmctrlPlacement(fixture.calls), true)
  assert.equal(fixture.calls.some(([c]) => c === 'gdbus'), false)
})

test('VS Code extension and GNOME extension use the same bus name', () => {
  const source = fs.readFileSync(installer, 'utf8')
  const gnome = source.split("<<'TB_GNOME_EXTENSION'\n")[1].split('\nTB_GNOME_EXTENSION')[0]
  const code = source.split("<<'TB_EXTENSION'\n")[1].split('\nTB_EXTENSION')[0]
  const pick = text => text.match(/'(dev\.matheusfs\.TerminalBeside)'/)?.[1]
  assert.equal(pick(gnome), 'dev.matheusfs.TerminalBeside')
  assert.equal(pick(code), 'dev.matheusfs.TerminalBeside')
})

test('installer registers the GNOME extension for the next shell start and prints the finishing steps', () => {
  const source = fs.readFileSync(installer, 'utf8')
  assert.ok(source.includes('gsettings set org.gnome.shell enabled-extensions'))
  assert.ok(source.includes('disable-user-extensions'))
  assert.ok(source.includes('gdbus'))
  const finish = source.slice(source.lastIndexOf('if [ "$session" = wayland ]'))
  assert.match(finish, /Alt\+F2/)
  assert.match(finish, /log out and back in so GNOME Shell loads the extension/)
  assert.match(finish, /Reload Window/)
  assert.match(finish, /Ctrl\+Alt\+S/)
})

const waylandCall = (method, args = []) => ['call', '--session', '--dest', 'dev.matheusfs.TerminalBeside', '--object-path', '/dev/matheusfs/TerminalBeside', '--method', `dev.matheusfs.TerminalBeside.${method}`, ...args]
const usedX11Tools = calls => calls.some(([c]) => ['xdotool', 'wmctrl', 'xprop', 'xrandr', 'xwininfo'].includes(c))

test('Wayland pairs through the GNOME extension without X11 tools', async () => {
  const fixture = runtime({ wayland: true, smart: true, delay: 2 })
  await fixture.command()
  assert.deepEqual(fixture.errors, [])
  assert.equal(usedX11Tools(fixture.calls), false)
  assert.equal(fixture.launches.length, 1)
  assert.equal(JSON.stringify(fixture.launches[0].args), JSON.stringify(['-T', "project with ' quotes;$()"]))
  const polls = fixture.calls.filter(([c, a]) => c === 'gdbus' && a.at(7)?.endsWith('.PairLaunched'))
  assert.equal(polls.length, 3)
  assert.deepEqual(polls[0][1], waylandCall('PairLaunched', ["'17'", "'42'", '4242', "'project with \\' quotes;$()'", "'Right'", '33.333333333333336', 'true']))
  assert.ok(fixture.calls.findIndex(([, a]) => a.at(7)?.endsWith('.FocusedWindow')) < fixture.calls.findIndex(([, a]) => a.at(7)?.endsWith('.PairLaunched')))
})

test('Wayland with smart off places once without linking', async () => {
  const fixture = runtime({ wayland: true, smart: false, side: 'Left', waylandClass: 'com.microsoft.VSCode' })
  await fixture.command()
  assert.deepEqual(fixture.errors, [])
  assert.equal(usedX11Tools(fixture.calls), false)
  const poll = fixture.calls.find(([c, a]) => c === 'gdbus' && a.at(7)?.endsWith('.PairLaunched'))
  assert.deepEqual(poll[1].slice(-3), ["'Left'", '33.333333333333336', 'false'])
})

test('Wayland failures before launch open no terminal', async () => {
  for (const [config, pattern] of [
    [{ noBus: true }, /GNOME extension.*log out/],
    [{ oldExtension: true }, /outdated.*log out/],
    [{ waylandClass: 'kitty' }, /Focus VS Code/],
    [{ missing: 'gdbus' }, /gdbus failed/]
  ]) {
    const fixture = runtime({ wayland: true, smart: true, ...config })
    await fixture.command()
    assert.equal(fixture.errors.length, 1, JSON.stringify(config))
    assert.match(fixture.errors[0], pattern)
    assert.equal(fixture.launches.length, 0)
    assert.equal(usedX11Tools(fixture.calls), false)
  }
})

test('Wayland startup timeout and launch errors report an error', async () => {
  for (const config of [{ timeout: true }, { launchError: true }]) {
    const fixture = runtime({ wayland: true, smart: true, ...config })
    await fixture.command()
    assert.equal(fixture.errors.length, 1, JSON.stringify(config))
    assert.equal(usedX11Tools(fixture.calls), false)
  }
})

test('GNOME extension exposes the Wayland methods it implements', () => {
  const source = fs.readFileSync(installer, 'utf8')
  const gnome = source.split("<<'TB_GNOME_EXTENSION'\n")[1].split('\nTB_GNOME_EXTENSION')[0]
  for (const method of ['Pair', 'FocusedWindow', 'PairLaunched']) {
    assert.ok(gnome.includes(`<method name="${method}">`), method)
    assert.ok(gnome.includes(`${method}Async(`), method)
  }
})

test('EchoFilter treats requested frames as echoes until they land or expire', async () => {
  const { EchoFilter } = await loadGeometry()
  let clock = 0
  const filter = new EchoFilter(() => clock, 1000)
  const target = rect(0, 0, 1280, 1080)
  // Nothing requested: every change is the user's.
  assert.equal(filter.isEcho('code', rect(5, 5, 100, 100)), false)
  filter.expect('code', rect(0, 0, 900, 1080))
  filter.expect('code', target)
  // Wayland applies a request later, so an intermediate frame while one is pending is ours.
  assert.equal(filter.isEcho('code', rect(300, 200, 800, 600)), true)
  // An older request landing clears it but keeps waiting for the newer one.
  assert.equal(filter.isEcho('code', rect(0, 0, 900, 1080)), true)
  assert.equal(filter.isEcho('code', rect(1, 0, 1279, 1080)), true)
  // Once the newest request has landed, the next change belongs to the user.
  assert.equal(filter.isEcho('code', rect(0, 0, 1500, 1080)), false)
  // Requests the client never honours stop masking user changes after the timeout.
  filter.expect('terminal', rect(1280, 0, 640, 1080))
  clock = 1001
  assert.equal(filter.isEcho('terminal', rect(1200, 0, 720, 1080)), false)
})

// Loads the real GNOME extension with fake gi modules, so pairing logic runs under Node.
async function loadGnomeExtension(windows, clock) {
  const source = fs.readFileSync(installer, 'utf8')
  const geometry = source.split("<<'TB_GNOME_GEOMETRY'\n")[1].split('\nTB_GNOME_GEOMETRY')[0]
  const extension = source.split("<<'TB_GNOME_EXTENSION'\n")[1].split('\nTB_GNOME_EXTENSION')[0]
  globalThis.global = { get_window_actors: () => windows.map(meta_window => ({ meta_window })) }
  globalThis.__tbClock = clock
  const stubs = "const Gio = {}\nconst GLib = { get_monotonic_time: () => globalThis.__tbClock() * 1000 }\nclass Extension {}\n"
  const body = extension
    .replace(/^import .*$/gm, '')
    .replace(/^export (function|class)/gm, '$1')
  const module = stubs + geometry.replace(/^export (function|class)/gm, '$1') + body
  return (await import('data:text/javascript;base64,' + Buffer.from(module).toString('base64'))).default
}

// A fake Mutter window. Wayland clients apply a requested frame only when ack() runs, and
// Mutter emits position-changed and size-changed separately for one frame change.
function fakeWindow(id, start, wayland) {
  const handlers = {}
  let current = { ...start }
  let pending = null
  const apply = r => {
    const movedTo = r.x !== current.x || r.y !== current.y
    const resized = r.width !== current.width || r.height !== current.height
    current = { ...r }
    if (movedTo) for (const h of handlers['position-changed'] ?? []) h()
    if (resized) for (const h of handlers['size-changed'] ?? []) h()
  }
  return {
    fullscreen: false, maximized_horizontally: false, maximized_vertically: false, appears_focused: false, minimized: false,
    minimize() { this.minimized = true; for (const h of handlers['notify::minimized'] ?? []) h() },
    unminimize() { this.minimized = false; for (const h of handlers['notify::minimized'] ?? []) h() },
    get_id: () => id,
    connect: (signal, handler) => { (handlers[signal] ??= []).push(handler); return handlers[signal].length },
    disconnect: () => {},
    get_frame_rect: () => ({ ...current }),
    get_work_area_current_monitor: () => rect(0, 0, 1920, 1040),
    move_resize_frame: (_user, x, y, width, height) => { if (wayland) pending = rect(x, y, width, height); else apply(rect(x, y, width, height)) },
    ack: () => { if (pending) { const r = pending; pending = null; apply(r) } }
  }
}

test('GNOME pairing puts a late Wayland terminal flush against the left edge', async () => {
  for (const [side, terminalRect, codeRect, codeFirst] of [
    ['Left', rect(0, 0, 640, 1040), rect(640, 0, 1280, 1040), true],
    ['Left', rect(0, 0, 640, 1040), rect(640, 0, 1280, 1040), false],
    ['Right', rect(1280, 0, 640, 1040), rect(0, 0, 1280, 1040), true]
  ]) {
    // VS Code is a native Wayland client too, so both frames land late in either order.
    const code = fakeWindow(1, rect(0, 0, 1920, 1040), true)
    // A freshly mapped terminal sits where Mutter cascaded it, until it acks the new frame.
    const terminal = fakeWindow(2, rect(50, 50, 700, 500), true)
    let clock = 0
    const Extension = await loadGnomeExtension([code, terminal], () => clock)
    const extension = new Extension()
    extension._pairs = new Set()
    extension._place(code, terminal, side, 100 / 3, true)
    for (const window of codeFirst ? [code, terminal] : [terminal, code]) window.ack()
    assert.deepEqual(terminal.get_frame_rect(), terminalRect, `${side} terminal frame`)
    assert.deepEqual(code.get_frame_rect(), codeRect, `${side} code frame`)
    assert.equal(extension._pairs.size, 1, `${side} pair stays linked`)
    if (side === 'Left') {
      // A real user resize after the echoes expire still drags the shared edge.
      clock = 2000
      terminal.move_resize_frame(true, 0, 0, 800, 1040)
      terminal.ack()
      code.ack()
      assert.deepEqual(code.get_frame_rect(), rect(800, 0, 1120, 1040), 'code follows a user resize')
    }
  }
})

test('GNOME pairing minimizes and restores both windows together', async () => {
  for (const [first, second] of [['code', 'terminal'], ['terminal', 'code']]) {
    const windows = { code: fakeWindow(1, rect(0, 0, 1920, 1040), false), terminal: fakeWindow(2, rect(50, 50, 700, 500), false) }
    const Extension = await loadGnomeExtension([windows.code, windows.terminal], () => 0)
    const extension = new Extension()
    extension._pairs = new Set()
    extension._place(windows.code, windows.terminal, 'Right', 100 / 3, true)
    windows[first].minimize()
    assert.equal(windows[second].minimized, true, `minimizing ${first} minimizes ${second}`)
    windows[first].unminimize()
    assert.equal(windows[second].minimized, false, `restoring ${first} restores ${second}`)
    assert.equal(extension._pairs.size, 1, 'pair stays linked')
  }
})
