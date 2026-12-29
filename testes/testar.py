#!/usr/bin/env python3
"""Roda o núcleo do Destrava no Wine com drivers simulados e confere que tudo
que ele muda muda de verdade e volta exatamente como estava.

Uso: testar.py teste.exe PASTA_DAS_DLLS
"""
import json, os, re, shutil, subprocess, sys
exe, dlls = os.path.abspath(sys.argv[1]), os.path.abspath(sys.argv[2])
base = os.path.abspath(os.environ.get('PREFIXO', '/tmp/casa/.wine'))
env = {'HOME': os.path.dirname(base), 'DESTRAVA_PLACA': os.environ.get('MARCA', 'nvidia'), 'RTX': os.environ.get('RTX', '4070'), 'PATH': os.environ['PATH'], 'LANG': 'C.UTF-8',
       'WINEDEBUG': '-all', 'WINEDLLOVERRIDES': 'mscoree,mshtml=;nvapi64,amdadlx64,nvml,powrprof=n', 'DISPLAY': os.environ.get('DISPLAY', ''), 'XAUTHORITY': os.environ.get('XAUTHORITY', '')}
c = f'{base}/drive_c'
falhas = 0

def ok(nome, cond, extra=''):
    global falhas
    falhas += not cond
    print(('ok    ' if cond else 'FALHA ') + nome, '' if cond else extra)

def wine(*a): return subprocess.run(['wine', *a], env=env, capture_output=True, text=True, timeout=120)
def reg(*a): return wine('reg', *a)

def pedir(*pedidos):
    ent = '\n'.join(m + ' ' + json.dumps(d) for m, d in pedidos) + '\n'
    r = subprocess.run(['wine', exe], env=env, input=ent, capture_output=True, text=True, timeout=180)
    l = [json.loads(x) for x in r.stdout.splitlines() if x.startswith('{')]
    if len(l) != len(pedidos): sys.exit('sem resposta: ' + r.stdout[-800:] + r.stderr[-1500:])
    return l

def foto():
    """Tudo o que o programa pode ter mudado no registro e nos drivers."""
    subprocess.run(['wineserver', '-w'], env=env, timeout=60)
    t = ''
    for f in ('user.reg', 'system.reg'):
        for bloco in open(f'{base}/{f}', encoding='latin1').read().split('\n\n'):
            if re.search(r'GameBar|GameDVR|GraphicsDrivers\]|DeviceGuard|Policies\\\\Microsoft|ContentDelivery|Panel\\\\Mouse|StickyKeys|Personalize|DirectX|StartupApproved|Services\\\\(Spooler|WSearch|SysMain|vgc)\]|Explorer\\\\Advanced', bloco.split('\n')[0]):
                linhas = [x for x in bloco.split('\n') if not x.startswith('#time')]
                linhas[0] = linhas[0].split('] ')[0]
                if len([x for x in linhas if x]) > 1: t += '\n'.join(linhas) + '\n'
    b = {}
    for f in ('nv-estado.bin', 'amd-estado.bin', 'energia-estado.bin'):
        p = f'{c}/{f}'
        b[f] = open(p, 'rb').read() if os.path.exists(p) else b''
    b['nv-estado.bin'] = b['nv-estado.bin'].strip(b'\0')
    return t, b

def limpar():
    for f in ('nv-estado.bin', 'amd-estado.bin', 'energia-estado.bin'):
        if os.path.exists(f'{c}/{f}'): os.remove(f'{c}/{f}')
    shutil.rmtree(f'{c}/ProgramData/Destrava', ignore_errors=True)

for d in ('nvapi64.dll', 'amdadlx64.dll', 'nvml.dll', 'powrprof.dll'): shutil.copy(f'{dlls}/{d}', f'{c}/windows/system32/{d}')
limpar()
wine('sc', 'delete', 'vgc')
wine('winecfg', '-v', 'win11')
# um PC com algumas coisas já mexidas pela pessoa
reg('add', r'HKCU\Control Panel\Mouse', '/v', 'MouseSpeed', '/d', '1', '/f')
reg('add', r'HKCU\Software\Microsoft\DirectX\UserGpuPreferences', '/v', 'DirectXUserGlobalSettings', '/d', 'VRROptimizeEnable=0;', '/f')
reg('add', r'HKCU\Software\Microsoft\Windows\CurrentVersion\Themes\Personalize', '/v', 'EnableTransparency', '/t', 'REG_DWORD', '/d', '0', '/f')
reg('add', r'HKCU\Software\Microsoft\Windows\CurrentVersion\Run', '/v', 'Programa Teste', '/d', 'x.exe', '/f')
for s in ('WSearch', 'SysMain'):
    wine('sc', 'create', s, 'binPath=', r'C:\windows\system32\svchost.exe', 'start=', 'auto')
wine('sc', 'delete', 'vgc')

[i] = pedir(('inicio', {}))
print(json.dumps(i['ok']['sistema'], ensure_ascii=False))
pedir(('plano', {'modo': 'equilibrado'}))
antes = foto()
modos = ['competitivo', 'equilibrado', 'qualidade']
for modo in modos:
    for vrr in (False, True):
        [p] = pedir(('plano', {'modo': modo, 'vrr': vrr}))
        ids = [x['id'] for x in p['ok']]
        r = pedir(('aplicar', {'modo': modo, 'vrr': vrr, 'ids': ids}), ('manterTela', {}), ('plano', {'modo': modo, 'vrr': vrr}))
        erros = [x for x in r[0]['ok']['resultados'] if x.get('erro')]
        ok(f'{modo} vrr={vrr}: {len(ids)} ajustes aplicados', not r[0]['erro'] and not erros and len(ids) > 3, str(r[0]))
        ok(f'{modo} vrr={vrr}: todos aparecem como feitos', all(x['feito'] for x in r[2]['ok']), str([x['id'] for x in r[2]['ok'] if not x['feito']]))
        ok(f'{modo} vrr={vrr}: há ajuste da placa', any(x.startswith(('nv-', 'amd-')) for x in ids), str(ids))
ok('algo mudou', foto() != antes)
[h] = pedir(('desfazer', {}))
ok('desfazer sem erros', all(not x.get('erro') for x in h['ok']) and len(h['ok']) > 3, str(h))
dep = foto()
ok('desfazer devolve tudo como estava', dep == antes, '\n--- antes\n' + antes[0] + '\n--- depois\n' + dep[0] + str(dep[1] == antes[1]))

[a] = pedir(('avancado', {}))
aj = {x['id']: x for x in a['ok']['ajustes']}
ok('o que a pessoa já fez aparece marcado', aj['adv-transparencia']['feito'])
ok('o que não fez aparece desmarcado', not aj['adv-mouse']['feito'] and not aj['adv-edge']['feito'])
ids = [k for k, x in aj.items() if not x['feito']]
r = pedir(*[('alternar', {'id': k, 'ligar': True}) for k in ids], ('avancado', {}))
ok(f'liga {len(ids)} opções avançadas', all(not x['erro'] for x in r), str([x for x in r if x['erro']]))
ok('todas ficam marcadas', all(x['feito'] for x in r[-1]['ok']['ajustes']), str([x['id'] for x in r[-1]['ok']['ajustes'] if not x['feito']]))
r = pedir(*[('alternar', {'id': k, 'ligar': False}) for k in ids], ('avancado', {}))
ok('desliga todas', all(not x['erro'] for x in r) and sorted(x['id'] for x in r[-1]['ok']['ajustes'] if not x['feito']) == sorted(ids), str(r)[-900:])
ok('avançado devolve tudo como estava', foto() == antes, foto()[0] + '\n\nANTES\n' + antes[0])
r = pedir(('alternar', {'id': 'adv-transparencia', 'ligar': False}), ('avancado', {}))
ok('desmarca o que a pessoa tinha feito por fora', not next(x for x in r[1]['ok']['ajustes'] if x['id'] == 'adv-transparencia')['feito'])
pedir(('alternar', {'id': 'adv-transparencia', 'ligar': True}))

prog = next(x for x in a['ok']['programas'] if x['nome'] == 'Programa Teste')
r = pedir(('alternarInicio', {'id': prog['id'], 'ligar': False}), ('avancado', {}), ('desfazer', {'id': prog['id']}), ('avancado', {}))
est = lambda x: next(p for p in x['ok']['programas'] if p['id'] == prog['id'])['ligado']
ok('tira e devolve programa da inicialização', prog['ligado'] and not est(r[1]) and est(r[3]))

wine('sc', 'create', 'vgc', 'binPath=', r'C:\x.exe')
reg('add', r'HKLM\SYSTEM\CurrentControlSet\Control\DeviceGuard\Scenarios\HypervisorEnforcedCodeIntegrity', '/v', 'Enabled', '/t', 'REG_DWORD', '/d', '1', '/f')
r = pedir(('avancado', {}), ('alternar', {'id': 'adv-integridade', 'ligar': True}))
x = next(x for x in r[0]['ok']['ajustes'] if x['id'] == 'adv-integridade')
ok('anti-cheat bloqueia a Integridade de Memória', 'Valorant' in x.get('travado', '') and 'Bloqueado' in r[1]['erro'], str(r))
wine('sc', 'delete', 'vgc')

# cópia de segurança adulterada não pode virar gravação livre no registro
p = f'{c}/ProgramData/Destrava/copia-de-seguranca.json'
d = json.load(open(p)); d['lista']['mal'] = {'id': 'mal', 'titulo': 'mal', 'quando': '2026-01-01T00:00:00Z', 'itens': {r'hklm/SOFTWARE\Golpe/x': {'existe': True, 'tipo': 4, 'dados': 'AQAAAA=='}}}
json.dump(d, open(p, 'w'))
[r] = pedir(('desfazer', {'id': 'mal'}))
ok('recusa cópia adulterada', r['ok'][0].get('erro') and 'Golpe' not in open(f'{base}/system.reg', encoding='latin1').read())
d['lista'].pop('mal'); json.dump(d, open(p, 'w'))
r = pedir(('abrir', {'link': 'https://golpe.com'}), ('plano', {'modo': 'x'}), ('formatar', {}), ('processos', {}))
ok('recusa pedidos desconhecidos', r[0]['erro'] and r[1]['erro'] and r[2]['erro'])
ok('mede processos', isinstance(r[3]['ok'], list), str(r[3]))

# raio-x, energia e fechar programas
r = pedir(('raiox', {}), ('energia', {}))
ex = {x['titulo']: x for x in r[0]['ok']}
if env['DESTRAVA_PLACA'] == 'amd': ok('vê o Smart Access Memory desligado', ex.get('Smart Access Memory', {}).get('situacao') == 'atencao', str(ex))
else: ok('vê ReBAR desligado e placa em x8', ex.get('Resizable BAR', {}).get('situacao') == 'atencao' and ex['Encaixe da placa de vídeo']['situacao'] == 'atencao', str(ex))
e = r[1]['ok']; ativo = lambda x: [p['id'] for p in x['planos'] if p['ativo']]
ok('mostra o plano atual e indica um', ativo(e) == ['equilibrado'] and sum(p['recomendado'] for p in e['planos']) == 1, str(e))
antes_e = foto()
r = pedir(('alternar', {'id': 'en-pcie', 'ligar': True}), ('alternar', {'id': 'en-usb', 'ligar': True}), ('plano-energia', {'id': 'maximo'}), ('energia', {}), ('plano-energia', {'id': 'alto'}), ('energia', {}), ('plano', {'modo': 'equilibrado', 'vrr': False}), ('desfazer', {}), ('energia', {}))
ok('cria o Desempenho máximo escondido e troca', not r[2]['erro'] and ativo(r[3]['ok']) == ['maximo'] and ativo(r[5]['ok']) == ['alto'], str(r[2:6]))
ok('plano alto aparece como certo na Otimizar', any(x['id'] == 'win-energia' and x['feito'] for x in r[6]['ok']))
ok('desfazer volta plano e opções', ativo(r[8]['ok']) == ['equilibrado'] and all(not x['feito'] for x in r[8]['ok']['ajustes']) and not any(x.get('erro') for x in r[7]['ok']), str(r[7:]))
w = subprocess.Popen(['wine', 'winemine'], env=env, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL); import time; time.sleep(4)
r = pedir(('fechar', {'id': 'winemine'}), ('fechar', {'id': 'nao-existe'}))
ok('não fecha parte do sistema', 'sistema' in r[0]['erro'] and w.poll() is None, str(r)); w.kill(); wine('taskkill', '/f', '/im', 'winemine.exe')
os.makedirs(f'{c}/Prog', exist_ok=True); shutil.copy(f'{c}/windows/system32/winemine.exe', f'{c}/Prog/joguinho.exe')
w = subprocess.Popen(['wine', r'C:\\Prog\\joguinho.exe'], env=env, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL); time.sleep(4)
r = pedir(('fechar', {'id': 'joguinho'})); ok('fecha um programa comum', not r[0]['erro'] and r[0]['ok'] is False, str(r))

r = pedir(('idioma', {'id': 'de'}), ('inicio', {}), ('idioma', {'id': 'xx'}))
ok('troca o idioma e recusa um desconhecido', r[1]['ok']['idioma'] == 'de' and r[2]['erro'], str(r)[:300])
ok('guarda o idioma', pedir(('inicio', {}))[0]['ok']['idioma'] == 'de'); pedir(('idioma', {'id': 'pt'}))

# atualizador: servidor local fazendo o papel do GitHub
import hashlib, http.server, threading
pasta = f'{c}/atualiza'; shutil.rmtree(pasta, ignore_errors=True); os.makedirs(pasta)
copia = f'{pasta}/Destrava.exe'; shutil.copy(exe, copia); velho = open(copia, 'rb').read()
corpo = velho + b'VERSAO NOVA'
rel = {}
class S(http.server.BaseHTTPRequestHandler):
    def do_GET(s):
        d = json.dumps(rel).encode() if s.path.startswith('/api/') and 'releases/latest' in s.path else corpo if s.path.endswith('Destrava.exe') else None
        s.send_response(200 if d else 404); s.end_headers(); s.wfile.write(d or b'')
    def log_message(*a): pass
srv = http.server.ThreadingHTTPServer(('127.0.0.1', 0), S); threading.Thread(target=srv.serve_forever, daemon=True).start()
url = f'http://127.0.0.1:{srv.server_port}'; env['DESTRAVA_GITHUB'] = url; guardado = exe; exe = copia
rep = 'guilhermerodrigodesene-netizen/destrava'
def lancar(versao, sha, link=None):
    rel.clear(); rel.update(tag_name='v' + versao, assets=[{'name': 'Destrava.exe', 'digest': 'sha256:' + sha, 'browser_download_url': link or f'{url}/arq/{rep}/releases/download/v{versao}/Destrava.exe'}])
certo = hashlib.sha256(corpo).hexdigest()
lancar('9.0.0', '0' * 64); r = pedir(('instalar', {}))
ok('recusa download que não confere', r[0]['erro'] and open(copia, 'rb').read() == velho, str(r))
lancar('9.0.0', certo, url + '/outro/Destrava.exe'); r = pedir(('instalar', {}))
ok('recusa download de outro endereço', r[0]['erro'] and open(copia, 'rb').read() == velho, str(r))
lancar('0.0.0', certo); r = pedir(('instalar', {}))
ok('não volta para versão igual ou velha', not r[0]['erro'] and open(copia, 'rb').read() == velho, str(r))
lancar('9.0.0', certo); r = pedir(('atualizar', {}), ('instalar', {}), ('inicio', {}))
ok('instala a versão nova com o programa aberto', not r[1]['erro'] and r[2]['ok']['nova'] == '9.0.0' and r[2]['ok']['instalada'] == '9.0.0' and open(copia, 'rb').read() == corpo, str(r[:2]))
r = pedir(('automatico', {'ligar': False}), ('inicio', {})); r2 = pedir(('inicio', {}))
ok('lembra a escolha de atualizar sozinho', not r[1]['ok']['automatico'] and not r2[0]['ok']['automatico'])
exe = guardado; env.pop('DESTRAVA_GITHUB')

print('\nfalhas:', falhas)
sys.exit(falhas > 0)
