#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
BKsoftware 服务控制系统 v3.0
=============================
服务状态监测 / 一键启停 / 终端弹窗 / 增删改
性能优化版 — 异步操作防卡死 / 并行停止 / 按钮防抖
"""

import tkinter as tk
import tkinter.font as tkfont
from tkinter import ttk, messagebox
import subprocess
import threading
import socket
import json
import os
from datetime import datetime
from concurrent.futures import ThreadPoolExecutor, as_completed

# ==================== 路径 ====================
SCRIPT_DIR = os.path.dirname(os.path.abspath(__file__))
CONFIG_FILE = os.path.join(SCRIPT_DIR, "services.json")

# ==================== 默认服务 ====================
DEFAULT_SERVICES = [
    {"name": "前端服务",    "port": 3200, "dir": r"e:\BK_office_space\WorkSpace\AlistProjectPersonal\web", "cmd": "npm run dev", "title": "Alist-GW-FE"},
    {"name": "后端服务",    "port": 8080, "dir": r"e:\BK_office_space\WorkSpace\AlistProjectPersonal\server", "cmd": ".\\alist-gateway.exe", "title": "Alist-GW-BE"},
    {"name": "Alist服务",  "port": 5244, "dir": r"e:\BK_office_space\WorkSpace\AlistProjectPersonal\alist", "cmd": ".\\alist.exe server", "title": "Alist-Engine"},
]

# ==================== 主题色 ====================
C = dict(
    bg='#F0F2F5', card='#FFFFFF', primary='#4F6EF7', primary_h='#3B5BDB',
    green='#22C55E', green_bg='#F0FDF4', red='#EF4444', red_bg='#FEF2F2',
    orange='#F59E0B', blue='#3B82F6', purple='#8B5CF6',
    text='#1E293B', text2='#64748B', text3='#94A3B8',
    border='#E2E8F0', border_h='#CBD5E1',
    term_bg='#0F172A', term_fg='#E2E8F0', term_bar='#1E293B',
    sidebar='#1E293B', sidebar_fg='#CBD5E1',
    disabled='#A0AEC0', disabled_bg='#CBD5E1',
)


# =====================================================================
#  ServiceManager — 进程管理 & 端口检测
# =====================================================================
class ServiceManager:
    def __init__(self):
        self.processes = {}
        self.threads = {}
        self.outputs = {}
        self.callbacks = {}
        self._lock = threading.Lock()

    @staticmethod
    def is_port_open(port):
        try:
            with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as s:
                s.settimeout(0.3)
                return s.connect_ex(('127.0.0.1', port)) == 0
        except Exception:
            return False

    def start(self, svc):
        name = svc['name']
        with self._lock:
            if name in self.processes and self.processes[name].poll() is None:
                return False, f"{name} 已在运行"
        cmd_str = f'title {svc["title"]} && cd /d "{svc["dir"]}" && {svc["cmd"]}'
        try:
            proc = subprocess.Popen(
                f'cmd /k "{cmd_str}"',
                stdout=subprocess.PIPE,
                stderr=subprocess.STDOUT, stdin=subprocess.DEVNULL,
                creationflags=subprocess.CREATE_NEW_PROCESS_GROUP,
                shell=True,
                text=True, errors='replace')
        except Exception as e:
            return False, str(e)
        with self._lock:
            self.processes[name] = proc
            self.outputs[name] = []
        def _reader():
            try:
                for line in iter(proc.stdout.readline, ''):
                    line = line.rstrip('\n')
                    with self._lock:
                        self.outputs.setdefault(name, []).append(line)
                        cb = self.callbacks.get(name)
                    if cb:
                        try: cb(line)
                        except: pass
            except: pass
        t = threading.Thread(target=_reader, daemon=True)
        t.start()
        with self._lock:
            self.threads[name] = t
        return True, f"{name} 已启动"

    def stop(self, name):
        with self._lock:
            proc = self.processes.get(name)
        if not proc or proc.poll() is not None:
            self._cleanup(name)
            return False, f"{name} 未在运行"
        pid = proc.pid
        try:
            subprocess.run(['taskkill', '/T', '/F', '/PID', str(pid)],
                           capture_output=True, timeout=8)
        except subprocess.TimeoutExpired:
            # taskkill 超时，尝试备用方案
            try:
                proc.terminate()
                proc.wait(timeout=3)
            except:
                try: proc.kill()
                except: pass
        except:
            try: proc.terminate(); proc.wait(timeout=3)
            except:
                try: proc.kill()
                except: pass
        self._cleanup(name)
        return True, f"{name} 已停止"

    def _cleanup(self, name):
        with self._lock:
            self.processes.pop(name, None)
            self.threads.pop(name, None)

    def get_output(self, name, last=0):
        with self._lock:
            return self.outputs.get(name, [])[last:]

    def is_running(self, name):
        with self._lock:
            proc = self.processes.get(name)
        return proc is not None and proc.poll() is None


# =====================================================================
#  StyledButton — 彩色按钮 (tk.Button 封装)
# =====================================================================
class StyledButton(tk.Button):
    def __init__(self, parent, text, command=None, bg_color=None,
                 fg_color='white', width=72, height=28, font_obj=None):
        bg = bg_color or C['primary']
        self._bg_normal = bg
        self._fg_normal = fg_color
        self._font_obj = font_obj
        super().__init__(parent, text=text, command=command,
                         bg=bg, activebackground=bg, activeforeground=fg_color,
                         fg=fg_color, relief='flat', bd=0,
                         font=font_obj,
                         cursor='hand2', padx=6, pady=2,
                         width=max(1, width // 10))
        self._bg = bg
        self.bind('<Enter>', lambda e: self._on_enter())
        self.bind('<Leave>', lambda e: self._on_leave())

    def _on_enter(self):
        if str(self['state']) != 'disabled':
            self.config(bg=self._lighten(self._bg))

    def _on_leave(self):
        if str(self['state']) != 'disabled':
            self.config(bg=self._bg)

    def set_disabled(self, disabled):
        if disabled:
            self.config(state='disabled', bg=C['disabled_bg'], fg=C['disabled'],
                        cursor='arrow')
        else:
            self.config(state='normal', bg=self._bg_normal, fg=self._fg_normal,
                        cursor='hand2')

    @staticmethod
    def _lighten(hex_color):
        try:
            r, g, b = int(hex_color[1:3],16), int(hex_color[3:5],16), int(hex_color[5:7],16)
            return f'#{min(255,r+25):02x}{min(255,g+25):02x}{min(255,b+25):02x}'
        except Exception:
            return hex_color


# =====================================================================
#  TerminalPopup — 终端输出弹窗
# =====================================================================
class TerminalPopup:
    def __init__(self, parent, svc, mgr, fonts=None):
        self.win = tk.Toplevel(parent)
        self.win.title(f"终端 — {svc['name']} (:{svc['port']})")
        self.win.geometry("860x540")
        self.win.configure(bg=C['term_bg'])
        self.win.minsize(520, 320)
        self.svc = svc
        self.mgr = mgr
        self.last_line = 0
        self.auto_scroll = tk.BooleanVar(value=True)
        self._alive = True

        f_title = fonts.get('term_title', ('Microsoft YaHei UI', 11, 'bold')) if fonts else ('Microsoft YaHei UI', 11, 'bold')
        f_port  = fonts.get('term_port', ('Consolas', 9)) if fonts else ('Consolas', 9)
        f_dot   = fonts.get('term_dot', ('Consolas', 12)) if fonts else ('Consolas', 12)
        f_text  = fonts.get('term_text', ('Consolas', 10)) if fonts else ('Consolas', 10)
        f_btn   = fonts.get('term_btn', ('Microsoft YaHei UI', 8)) if fonts else ('Microsoft YaHei UI', 8)
        f_footer= fonts.get('term_footer', ('Microsoft YaHei UI', 8)) if fonts else ('Microsoft YaHei UI', 8)

        # 顶栏
        tb = tk.Frame(self.win, bg=C['term_bar'], padx=10, pady=6)
        tb.pack(fill='x')
        tk.Label(tb, text=f"\u25cf  {svc['name']}", bg=C['term_bar'],
                 fg=C['term_fg'], font=f_title).pack(side='left')
        tk.Label(tb, text=f"端口 {svc['port']}", bg=C['term_bar'],
                 fg=C['text3'], font=f_port).pack(side='left', padx=(12, 0))
        self.status_dot = tk.Label(tb, text="\u25cf", bg=C['term_bar'], fg=C['text3'],
                                   font=f_dot)
        self.status_dot.pack(side='left', padx=(16, 0))

        btn_style = dict(bg='#334155', fg=C['term_fg'], relief='flat',
                         font=f_btn, cursor='hand2', padx=8, pady=2)
        tk.Button(tb, text="清空", command=self._clear, **btn_style).pack(side='right', padx=2)
        tk.Checkbutton(tb, text="自动滚动", variable=self.auto_scroll,
                       bg=C['term_bar'], fg=C['text3'], selectcolor='#334155',
                       activebackground=C['term_bar'], activeforeground=C['term_fg'],
                       font=f_btn).pack(side='right', padx=4)

        # 文本区
        frame = tk.Frame(self.win, bg=C['term_bg'])
        frame.pack(fill='both', expand=True, padx=6, pady=(0, 2))
        self.text = tk.Text(frame, bg=C['term_bg'], fg=C['term_fg'],
                            font=f_text, relief='flat', wrap='none',
                            insertbackground=C['term_fg'], selectbackground='#334155',
                            padx=10, pady=8, borderwidth=0)
        sb = tk.Scrollbar(frame, orient='vertical', command=self.text.yview)
        self.text.configure(yscrollcommand=sb.set)
        sb.pack(side='right', fill='y')
        self.text.pack(fill='both', expand=True)
        self.text.tag_config('info', foreground='#7DD3FC')
        self.text.tag_config('ok', foreground='#86EFAC')
        self.text.tag_config('warn', foreground='#FDE68A')
        self.text.tag_config('err', foreground='#FCA5A5')
        self.text.insert('end', f"[{datetime.now():%H:%M:%S}] 等待输出...\n", 'info')

        # 底栏
        self.footer = tk.Label(self.win, text="就绪", bg='#1D4ED8', fg='white',
                               font=f_footer, anchor='w', padx=10, pady=3)
        self.footer.pack(fill='x', side='bottom')

        self.win.protocol("WM_DELETE_WINDOW", self._on_close)
        self._poll()

    def _poll(self):
        if not self._alive:
            return
        try:
            if not self.win.winfo_exists():
                self._alive = False
                return
        except:
            self._alive = False
            return
        lines = self.mgr.get_output(self.svc['name'], self.last_line)
        if lines:
            for line in lines:
                tag = None; low = line.lower()
                if 'error' in low or 'fail' in low or 'exception' in low: tag = 'err'
                elif 'warn' in low: tag = 'warn'
                elif 'now listening' in low or 'application started' in low: tag = 'ok'
                self.text.insert('end', line + '\n', tag)
            self.last_line += len(lines)
            if self.auto_scroll.get(): self.text.see('end')
        running = self.mgr.is_port_open(self.svc['port'])
        self.status_dot.config(fg=C['green'] if running else C['red'])
        status = "运行中" if running else "已停止"
        self.footer.config(text=f"  {status}  |  输出行数: {self.last_line}  |  {datetime.now():%H:%M:%S}")
        self.win.after(1000, self._poll)

    def _clear(self):
        self.text.delete('1.0', 'end')
        self.last_line = len(self.mgr.outputs.get(self.svc['name'], []))

    def _on_close(self):
        self._alive = False
        self.win.destroy()


# =====================================================================
#  ServiceDialog — 新增 / 编辑服务弹窗
# =====================================================================
class ServiceDialog:
    def __init__(self, parent, title_text="新增服务", data=None):
        self.result = None
        self.win = tk.Toplevel(parent)
        self.win.title(title_text)
        self.win.geometry("560x420")
        self.win.resizable(False, False)
        self.win.transient(parent)
        self.win.grab_set()
        self.win.configure(bg=C['card'])

        main = tk.Frame(self.win, bg=C['card'], padx=24, pady=20)
        main.pack(fill='both', expand=True)

        self.fields = {}
        labels = [('服务名称:', 'name'), ('端口号:', 'port'),
                  ('工作目录:', 'dir'), ('启动命令:', 'cmd'),
                  ('窗口标题:', 'title')]
        for i, (lbl, key) in enumerate(labels):
            tk.Label(main, text=lbl, font=('Microsoft YaHei UI', 10),
                     bg=C['card'], fg=C['text']).grid(
                row=i, column=0, sticky='e', padx=(0, 10), pady=7)
            var = tk.StringVar()
            ent = tk.Entry(main, textvariable=var, width=46,
                           font=('Consolas', 10), relief='solid', bd=1)
            ent.grid(row=i, column=1, sticky='ew', pady=7)
            self.fields[key] = var
        # 浏览按钮
        tk.Button(main, text="浏览", command=self._browse,
                  font=('Microsoft YaHei UI', 9), cursor='hand2',
                  bg=C['primary'], fg='white', relief='flat', padx=8
                  ).grid(row=2, column=2, padx=(8, 0))
        main.columnconfigure(1, weight=1)

        if data:
            for k, v in data.items():
                if k in self.fields: self.fields[k].set(str(v))

        # 分隔线
        sep = tk.Frame(main, height=1, bg=C['border'])
        sep.grid(row=5, column=0, columnspan=3, sticky='ew', pady=(16, 12))

        # 按钮
        bf = tk.Frame(main, bg=C['card'])
        bf.grid(row=6, column=0, columnspan=3)
        tk.Button(bf, text="  确定  ", command=self._ok, width=10,
                  font=('Microsoft YaHei UI', 10), cursor='hand2',
                  bg=C['primary'], fg='white', relief='flat', padx=8
                  ).pack(side='left', padx=8)
        tk.Button(bf, text="  取消  ", command=self.win.destroy, width=10,
                  font=('Microsoft YaHei UI', 10),
                  bg=C['border'], fg=C['text'], relief='flat', padx=8
                  ).pack(side='left', padx=8)

        self.win.bind('<Return>', lambda e: self._ok())
        self.win.bind('<Escape>', lambda e: self.win.destroy())

    def _browse(self):
        from tkinter import filedialog
        d = filedialog.askdirectory()
        if d: self.fields['dir'].set(d)

    def _ok(self):
        name = self.fields['name'].get().strip()
        port_str = self.fields['port'].get().strip()
        d = self.fields['dir'].get().strip()
        if not name:
            messagebox.showwarning("提示", "服务名称不能为空", parent=self.win); return
        if not port_str or not port_str.isdigit() or not (1 <= int(port_str) <= 65535):
            messagebox.showwarning("提示", "端口号须为 1~65535", parent=self.win); return
        if d and not os.path.isdir(d):
            messagebox.showwarning("提示", f"目录不存在:\n{d}", parent=self.win); return
        self.result = {
            'name': name, 'port': int(port_str), 'dir': d,
            'cmd': self.fields['cmd'].get().strip(),
            'title': self.fields['title'].get().strip() or f"Service-{name}"
        }
        self.win.destroy()


# =====================================================================
#  ServiceMonitorApp — 主界面
# =====================================================================
class ServiceMonitorApp:
    def __init__(self, root):
        self.root = root
        self.mgr = ServiceManager()
        self.svcs = []
        self.rows = {}
        self.terminals = {}
        self.log_lines = []
        self._scale_debounce = None
        self._operating = False  # 防重复点击锁
        self._selected = set()   # 当前选中的服务名称集合
        self._check_vars = {}    # name -> BooleanVar 映射

        # 基准尺寸 & 字体缩放
        self.BASE_W = 1020
        self._all_fonts = []
        self._scale_factor = 1.0

        # ---- 创建所有字体对象 ----
        def F(family, size, weight='normal'):
            f = tkfont.Font(family=family, size=size, weight=weight)
            self._all_fonts.append((f, size))
            return f

        self.f_title      = F('Microsoft YaHei UI', 16, 'bold')
        self.f_subtitle   = F('Microsoft YaHei UI', 14)
        self.f_svc_name   = F('Microsoft YaHei UI', 11, 'bold')
        self.f_body       = F('Microsoft YaHei UI', 10)
        self.f_body_bold  = F('Microsoft YaHei UI', 10, 'bold')
        self.f_small      = F('Microsoft YaHei UI', 9)
        self.f_btn        = F('Microsoft YaHei UI', 9)
        self.f_btn_sm     = F('Microsoft YaHei UI', 8)
        self.f_mono       = F('Consolas', 10)
        self.f_mono_sm    = F('Consolas', 9)
        self.f_mono_xs    = F('Consolas', 8)
        self.f_status_dot = F('Consolas', 16)
        self.f_term_title = F('Microsoft YaHei UI', 11, 'bold')
        self.f_term_port  = F('Consolas', 9)
        self.f_term_dot   = F('Consolas', 12)
        self.f_term_text  = F('Consolas', 10)
        self.f_term_footer= F('Microsoft YaHei UI', 8)
        self.f_version    = F('Consolas', 9)

        self._load_config()
        self._setup_window()
        self._build_ui()
        self._refresh_all()
        self._poll_status()
        self._log("应用程序已启动")

        # 绑定窗口缩放
        self.root.bind('<Configure>', self._on_resize)

    def _setup_window(self):
        self.root.title("BKsoftware 服务控制系统 v3.0")
        self.root.geometry("1020x720")
        self.root.minsize(780, 480)
        self.root.configure(bg=C['bg'])
        try:
            from ctypes import windll
            windll.shcore.SetProcessDpiAwareness(1)
        except: pass

    # ---- 配置 ----
    def _load_config(self):
        if os.path.exists(CONFIG_FILE):
            try:
                with open(CONFIG_FILE, 'r', encoding='utf-8') as f:
                    data = json.load(f)
                # 兼容旧格式：列表 or 字典
                if isinstance(data, list):
                    self.svcs = data
                    self._selected = {s['name'] for s in self.svcs}
                elif isinstance(data, dict):
                    self.svcs = data.get('services', [])
                    self._selected = set(data.get('selected', [s['name'] for s in self.svcs]))
                else:
                    raise ValueError
                return
            except: pass
        self.svcs = [s.copy() for s in DEFAULT_SERVICES]
        self._selected = {s['name'] for s in self.svcs}
        self._save_config()

    def _save_config(self):
        with open(CONFIG_FILE, 'w', encoding='utf-8') as f:
            json.dump({'services': self.svcs, 'selected': list(self._selected)},
                      f, ensure_ascii=False, indent=2)

    def _log(self, msg):
        line = f"[{datetime.now():%H:%M:%S}] {msg}"
        self.log_lines.append(line)
        if hasattr(self, 'log_text'):
            self.log_text.config(state='normal')
            self.log_text.delete('1.0', 'end')
            self.log_text.insert('end', '\n'.join(self.log_lines[-50:]))
            self.log_text.see('end')
            self.log_text.config(state='disabled')

    # ==================== 按钮状态管理 ====================
    def _set_buttons_disabled(self, disabled):
        """批量禁用/启用所有操作按钮，防止操作期间重复点击"""
        self._operating = disabled
        for row_data in self.rows.values():
            for btn in row_data.get('buttons', []):
                btn.set_disabled(disabled)
        for btn in self._header_btns.values():
            btn.set_disabled(disabled)
        if disabled:
            self.root.config(cursor='watch')
        else:
            self.root.config(cursor='')

    def _set_status(self, text):
        """更新状态栏文字"""
        if hasattr(self, 'status_lbl'):
            self.status_lbl.config(text=text)
        self.root.update_idletasks()

    # ==================== 窗口缩放 ====================
    def _on_resize(self, event):
        if event.widget is not self.root: return
        if self._scale_debounce:
            self.root.after_cancel(self._scale_debounce)
        self._scale_debounce = self.root.after(120, self._apply_scale)

    def _apply_scale(self):
        w = max(self.BASE_W, self.root.winfo_width())
        new_scale = w / self.BASE_W
        if abs(new_scale - self._scale_factor) < 0.02: return
        self._scale_factor = new_scale
        for font_obj, base_size in self._all_fonts:
            font_obj.configure(size=max(7, round(base_size * new_scale)))

    # ==================== 构建 UI ====================
    def _build_ui(self):
        self._build_header()
        self._build_service_list()
        self._build_log_panel()
        self._build_statusbar()

    def _build_header(self):
        hdr = tk.Frame(self.root, bg=C['card'], padx=20, pady=12)
        hdr.pack(fill='x')
        sep = tk.Frame(hdr, height=1, bg=C['border'])

        left = tk.Frame(hdr, bg=C['card'])
        left.pack(side='left')
        tk.Label(left, text="BKsoftware", font=self.f_title,
                 bg=C['card'], fg=C['primary']).pack(side='left')
        tk.Label(left, text=" 服务控制系统", font=self.f_subtitle,
                 bg=C['card'], fg=C['text']).pack(side='left')
        tk.Label(left, text="  v3.0", font=self.f_version,
                 bg=C['card'], fg=C['text3']).pack(side='left', padx=(4, 0))

        right = tk.Frame(hdr, bg=C['card'])
        right.pack(side='right')
        btn_kw = dict(width=80, height=30, font_obj=self.f_btn)
        self._header_btns = {}
        btn_all_start = StyledButton(right, "启动已选", command=self._start_all,
                                     bg_color=C['green'], **btn_kw)
        btn_all_start.pack(side='left', padx=4)
        self._header_btns['start_all'] = btn_all_start

        btn_all_stop = StyledButton(right, "停止已选", command=self._stop_all,
                                    bg_color=C['red'], **btn_kw)
        btn_all_stop.pack(side='left', padx=4)
        self._header_btns['stop_all'] = btn_all_stop

        btn_refresh = StyledButton(right, "刷新状态", command=self._refresh_all,
                                   bg_color=C['blue'], **btn_kw)
        btn_refresh.pack(side='left', padx=4)
        self._header_btns['refresh'] = btn_refresh

        btn_add = StyledButton(right, "新增服务", command=self._add_svc,
                               bg_color=C['purple'], **btn_kw)
        btn_add.pack(side='left', padx=4)
        self._header_btns['add'] = btn_add

        sep.pack(fill='x', side='bottom')

    def _build_service_list(self):
        container = tk.Frame(self.root, bg=C['bg'])
        container.pack(fill='both', expand=True, padx=16, pady=12)

        # 列标题行（含全选按钮）
        col_hdr = tk.Frame(container, bg=C['bg'])
        col_hdr.pack(fill='x')

        # 全选 / 取消全选 按钮
        self._select_all_var = tk.BooleanVar(value=True)
        self._select_all_cb = tk.Checkbutton(
            col_hdr, text="全选", variable=self._select_all_var,
            command=self._toggle_select_all,
            bg=C['bg'], fg=C['primary'], activebackground=C['bg'],
            activeforeground=C['primary'], selectcolor=C['card'],
            font=self.f_small, cursor='hand2', anchor='w', padx=6, width=6)
        self._select_all_cb.pack(side='left')

        cols = [('状态', 10), ('服务名称', 22), ('端口', 12), ('进程PID', 12)]
        for text, w in cols:
            tk.Label(col_hdr, text=text, bg=C['bg'], fg=C['text3'],
                     font=self.f_small, width=w,
                     anchor='w', padx=6).pack(side='left')
        tk.Label(col_hdr, text="操作", bg=C['bg'], fg=C['text3'],
                 font=self.f_small, anchor='w', padx=6
                 ).pack(side='left')

        canvas_frame = tk.Frame(container, bg=C['bg'])
        canvas_frame.pack(fill='both', expand=True, pady=(6, 0))
        self.canvas = tk.Canvas(canvas_frame, highlightthickness=0, bg=C['bg'])
        scrollbar = ttk.Scrollbar(canvas_frame, orient='vertical', command=self.canvas.yview)
        self.list_body = tk.Frame(self.canvas, bg=C['bg'])
        self.list_body.bind('<Configure>',
                            lambda e: self.canvas.configure(scrollregion=self.canvas.bbox('all')))
        self.canvas.create_window((0, 0), window=self.list_body, anchor='nw')
        self.canvas.configure(yscrollcommand=scrollbar.set)
        self.canvas.pack(side='left', fill='both', expand=True)
        scrollbar.pack(side='right', fill='y')
        self.canvas.bind_all("<MouseWheel>",
                             lambda e: self.canvas.yview_scroll(int(-1*(e.delta/120)), "units"))
        self._render_rows()

    def _render_rows(self):
        for w in self.list_body.winfo_children(): w.destroy()
        self.rows.clear()
        self._check_vars.clear()
        for i, svc in enumerate(self.svcs):
            self._create_card(svc, i)
        self._sync_select_all_var()

    def _create_card(self, svc, idx):
        name = svc['name']
        card = tk.Frame(self.list_body, bg=C['card'], highlightbackground=C['border'],
                        highlightthickness=1)
        card.pack(fill='x', pady=4)

        pad = tk.Frame(card, bg=C['card'], padx=14, pady=10)
        pad.pack(fill='x')

        # 勾选框
        var = tk.BooleanVar(value=(name in self._selected))
        cb = tk.Checkbutton(
            pad, variable=var,
            command=lambda n=name, v=var: self._on_check(n, v.get()),
            bg=C['card'], activebackground=C['card'],
            selectcolor=C['card'], cursor='hand2')
        cb.pack(side='left')
        self._check_vars[name] = var

        dot = tk.Label(pad, text="\u25cf", bg=C['card'], fg=C['text3'],
                       font=self.f_status_dot, width=3)
        dot.pack(side='left')

        name_lbl = tk.Label(pad, text=name, bg=C['card'], fg=C['text'],
                            font=self.f_svc_name, width=18, anchor='w')
        name_lbl.pack(side='left', padx=(4, 0))

        port_lbl = tk.Label(pad, text=f":{svc['port']}", bg=C['card'], fg=C['text2'],
                            font=self.f_mono, width=8)
        port_lbl.pack(side='left', padx=(8, 0))

        pid_lbl = tk.Label(pad, text="—", bg=C['card'], fg=C['text3'],
                           font=self.f_mono_sm, width=8)
        pid_lbl.pack(side='left', padx=(8, 0))

        btn_area = tk.Frame(pad, bg=C['card'])
        btn_area.pack(side='left', fill='x', expand=True)

        bc = dict(width=62, height=26, font_obj=self.f_btn_sm)
        buttons = []
        b_start = StyledButton(btn_area, "启动", command=lambda n=name: self._start_one(n),
                               bg_color=C['green'], **bc)
        b_start.pack(side='left', padx=2)
        buttons.append(b_start)

        b_stop = StyledButton(btn_area, "停止", command=lambda n=name: self._stop_one(n),
                              bg_color=C['red'], **bc)
        b_stop.pack(side='left', padx=2)
        buttons.append(b_stop)

        b_term = StyledButton(btn_area, "终端", command=lambda s=svc: self._open_terminal(s),
                              bg_color=C['blue'], **bc)
        b_term.pack(side='left', padx=2)
        buttons.append(b_term)

        b_edit = StyledButton(btn_area, "编辑", command=lambda n=name: self._edit_svc(n),
                              bg_color=C['orange'], **bc)
        b_edit.pack(side='left', padx=2)
        buttons.append(b_edit)

        b_del = StyledButton(btn_area, "删除", command=lambda n=name: self._delete_svc(n),
                             bg_color=C['text3'], **bc)
        b_del.pack(side='left', padx=2)
        buttons.append(b_del)

        self.rows[name] = dict(dot=dot, port_lbl=port_lbl, pid_lbl=pid_lbl,
                               name_lbl=name_lbl, card=card, buttons=buttons, cb_var=var)

    def _build_log_panel(self):
        log_frame = tk.LabelFrame(self.root, text=" 运行日志 ",
                                  font=self.f_small,
                                  bg=C['card'], fg=C['text2'],
                                  highlightcolor=C['border'], padx=6, pady=4)
        log_frame.pack(fill='x', padx=16, pady=(0, 8))
        self.log_text = tk.Text(log_frame, height=4, bg=C['term_bg'], fg=C['term_fg'],
                                font=self.f_mono_sm, relief='flat',
                                wrap='none', state='disabled',
                                insertbackground=C['term_fg'], padx=8, pady=4,
                                borderwidth=0)
        self.log_text.pack(fill='x')

    def _build_statusbar(self):
        bar = tk.Frame(self.root, bg=C['sidebar'], padx=14, pady=4)
        bar.pack(fill='x', side='bottom')
        self.status_lbl = tk.Label(bar, text="就绪", bg=C['sidebar'], fg=C['sidebar_fg'],
                                   font=self.f_small, anchor='w')
        self.status_lbl.pack(side='left')
        self.clock_lbl = tk.Label(bar, text="", bg=C['sidebar'], fg=C['text3'],
                                  font=self.f_mono_sm)
        self.clock_lbl.pack(side='right')

    # ==================== 选择管理 ====================
    def _on_check(self, name, checked):
        """单个服务勾选变化回调"""
        if checked:
            self._selected.add(name)
        else:
            self._selected.discard(name)
        self._sync_select_all_var()
        self._update_status_selection()
        self._save_config()

    def _toggle_select_all(self):
        """全选 / 取消全选 切换"""
        select_all = self._select_all_var.get()
        for name in [s['name'] for s in self.svcs]:
            var = self._check_vars.get(name)
            if var:
                var.set(select_all)
            if select_all:
                self._selected.add(name)
            else:
                self._selected.discard(name)
        self._update_status_selection()
        self._save_config()

    def _sync_select_all_var(self):
        """同步全选复选框状态"""
        all_names = {s['name'] for s in self.svcs}
        self._select_all_var.set(self._selected >= all_names and len(all_names) > 0)

    def _get_selected_svcs(self):
        """返回已选中的服务列表（保持原顺序）"""
        return [s for s in self.svcs if s['name'] in self._selected]

    def _update_status_selection(self):
        """更新状态栏中的选中计数"""
        sel = len(self._selected)
        total = len(self.svcs)
        running = sum(1 for s in self.svcs
                      if self.mgr.is_port_open(s['port']) or self.mgr.is_running(s['name']))
        if hasattr(self, 'status_lbl'):
            self.status_lbl.config(
                text=f"  已选 {sel}/{total} 项  |  {running}/{total} 项运行中  |  配置: {CONFIG_FILE}")

    # ==================== 状态刷新 ====================
    def _refresh_all(self):
        running = 0
        for svc in self.svcs:
            name = svc['name']
            is_up = self.mgr.is_port_open(svc['port']) or self.mgr.is_running(name)
            row = self.rows.get(name)
            if row:
                color = C['green'] if is_up else C['red']
                row['dot'].config(fg=color)
                pid = self.mgr.processes.get(name)
                row['pid_lbl'].config(
                    text=str(pid.pid) if pid and pid.poll() is None else "—")
                # 未选中的服务卡片降低视觉权重
                if name in self._selected:
                    row['card'].config(highlightbackground=C['border'])
                    row['name_lbl'].config(fg=C['text'])
                else:
                    row['card'].config(highlightbackground=C['bg'])
                    row['name_lbl'].config(fg=C['text3'])
            if is_up: running += 1
        self._update_status_selection()
        self.clock_lbl.config(text=datetime.now().strftime("%H:%M:%S"))

    def _poll_status(self):
        self._refresh_all()
        self.root.after(3000, self._poll_status)

    # ==================== 服务操作（全部异步化） ====================
    def _start_one(self, name):
        if self._operating:
            return
        svc = next((s for s in self.svcs if s['name'] == name), None)
        if not svc: return
        if self.mgr.is_port_open(svc['port']):
            messagebox.showinfo("提示", f"{name} 已在运行 (:{svc['port']})")
            return
        self._set_buttons_disabled(True)
        self._set_status(f"  正在启动 {name}...")
        def _do():
            ok, msg = self.mgr.start(svc)
            self.root.after(0, lambda: self._on_start_done(ok, msg, svc))
        threading.Thread(target=_do, daemon=True).start()

    def _on_start_done(self, ok, msg, svc):
        self._log(msg)
        self._set_buttons_disabled(False)
        self._refresh_all()
        if ok:
            self.root.after(1500, lambda s=svc: self._open_terminal(s))

    def _stop_one(self, name):
        if self._operating:
            return
        self._set_buttons_disabled(True)
        self._set_status(f"  正在停止 {name}...")
        def _do():
            ok, msg = self.mgr.stop(name)
            self.root.after(0, lambda: self._on_stop_done(ok, msg, name))
        threading.Thread(target=_do, daemon=True).start()

    def _on_stop_done(self, ok, msg, name):
        self._log(msg)
        self._set_buttons_disabled(False)
        self._refresh_all()

    def _start_all(self):
        if self._operating:
            return
        selected = self._get_selected_svcs()
        if not selected:
            messagebox.showinfo("提示", "请先勾选要启动的服务")
            return
        self._set_buttons_disabled(True)
        names = '、'.join(s['name'] for s in selected)
        self._set_status(f"  正在启动已选服务: {names}...")
        def _do():
            n = 0
            started = []
            for svc in selected:
                if not self.mgr.is_port_open(svc['port']):
                    ok, _ = self.mgr.start(svc)
                    if ok:
                        n += 1
                        started.append(svc)
            self.root.after(0, lambda: self._on_start_all_done(n, started))
        threading.Thread(target=_do, daemon=True).start()

    def _on_start_all_done(self, n, started_svcs):
        self._log(f"启动已选服务: 已发送 {n} 项启动指令")
        self._set_buttons_disabled(False)
        self._refresh_all()
        messagebox.showinfo("启动完成", f"已发送 {n} 项服务启动指令")
        for svc in started_svcs:
            self.root.after(1500, lambda s=svc: self._open_terminal(s))

    def _stop_all(self):
        if self._operating:
            return
        selected = self._get_selected_svcs()
        if not selected:
            messagebox.showinfo("提示", "请先勾选要停止的服务")
            return
        names = '、'.join(s['name'] for s in selected)
        if not messagebox.askyesno("停止已选服务", f"确认停止以下已选中的服务？\n\n{names}"):
            return
        self._set_buttons_disabled(True)
        self._set_status(f"  正在停止已选服务: {names}...")
        def _do():
            results = {}
            with ThreadPoolExecutor(max_workers=max(1, len(selected))) as executor:
                futures = {}
                for svc in selected:
                    f = executor.submit(self.mgr.stop, svc['name'])
                    futures[f] = svc['name']
                for f in as_completed(futures):
                    name = futures[f]
                    try:
                        results[name] = f.result()
                    except Exception as e:
                        results[name] = (False, f"{name} 停止异常: {e}")
            n = sum(1 for ok, _ in results.values() if ok)
            msgs = [msg for _, msg in results.values()]
            self.root.after(0, lambda: self._on_stop_all_done(n, msgs))
        threading.Thread(target=_do, daemon=True).start()

    def _on_stop_all_done(self, n, msgs):
        for msg in msgs:
            self._log(msg)
        self._log(f"停止已选服务: 已停止 {n} 项服务")
        self._set_buttons_disabled(False)
        self._refresh_all()

    def _get_term_fonts(self):
        return dict(term_title=self.f_term_title, term_port=self.f_term_port,
                    term_dot=self.f_term_dot, term_text=self.f_term_text,
                    term_btn=self.f_btn_sm, term_footer=self.f_term_footer)

    def _open_terminal(self, svc):
        name = svc['name']
        if name in self.terminals:
            try:
                self.terminals[name].win.lift()
                self.terminals[name].win.focus_force()
                return
            except: del self.terminals[name]
        self.terminals[name] = TerminalPopup(self.root, svc, self.mgr, fonts=self._get_term_fonts())

    # ==================== 增删改 ====================
    def _add_svc(self):
        if self._operating:
            return
        dlg = ServiceDialog(self.root, "新增服务")
        self.root.wait_window(dlg.win)
        if dlg.result:
            if dlg.result['name'] in [s['name'] for s in self.svcs]:
                messagebox.showerror("错误", f"服务「{dlg.result['name']}」已存在")
                return
            self.svcs.append(dlg.result)
            self._save_config()
            self._render_rows()
            self._refresh_all()
            self._log(f"新增服务: {dlg.result['name']}")

    def _edit_svc(self, name):
        if self._operating:
            return
        svc = next((s for s in self.svcs if s['name'] == name), None)
        if not svc: return
        dlg = ServiceDialog(self.root, f"编辑服务: {name}", svc)
        self.root.wait_window(dlg.win)
        if dlg.result:
            old = svc['name']
            self.svcs[self.svcs.index(svc)] = dlg.result
            self._save_config()
            self._render_rows()
            self._refresh_all()
            self._log(f"编辑服务: {old} → {dlg.result['name']}")

    def _delete_svc(self, name):
        if self._operating:
            return
        if not messagebox.askyesno("删除确认", f"确认删除服务「{name}」？"):
            return
        if self.mgr.is_running(name): self.mgr.stop(name)
        self.svcs = [s for s in self.svcs if s['name'] != name]
        self._save_config()
        self._render_rows()
        self._refresh_all()
        self._log(f"删除服务: {name}")


# =====================================================================
#  入口
# =====================================================================
def main():
    root = tk.Tk()
    app = ServiceMonitorApp(root)
    root.mainloop()

if __name__ == '__main__':
    main()
