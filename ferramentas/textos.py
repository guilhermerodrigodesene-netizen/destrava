#!/usr/bin/env python3
"""Confere as traduções de ui/idiomas contra os textos em português do código.

textos.py            avisa o que falta, o que sobra e o que está sem os mesmos {}
textos.py --lista    mostra todos os textos em português, um por linha
"""
import glob, html, json, re, sys
achados = {}
def add(t):
    t = re.sub(r'%(?:\.0f|08x|[dswq])', '{}', t).replace('%%', '%').strip() if '%' in t else t.strip()
    if re.search(r'[A-Za-zÀ-ú]{2}', t): achados.setdefault(t)

pag = open('ui/index.html', encoding='utf-8').read()
corpo, js = pag[pag.index('<body'):].split('<script>', 1)
corpo = re.sub(r'<select.*?</select>', '', re.sub(r'<svg.*?</svg>', '', corpo, flags=re.S), flags=re.S).replace('Destrava</div>', '</div>')
for t in re.findall(r'>([^<>]+)<', corpo): add(html.unescape(t))
for t in re.findall(r'(?:aria-label|title)="([^"]+)"', corpo) + ['Idioma']: add(t)
for t in re.findall(r"T\('((?:[^'\\]|\\.)*)'", js): add(t)
for a in re.findall(r"qt\(\w[\w.]*,'([^']*)','([^']*)'\)", js):
    for t in a: add(t)

# do Go interessam frases e nomes; ficam de fora caminhos, chaves e nomes de função
FORA = re.compile(r'^(Enabled|Spooler|Initialize|Flags|Windows|Run|SetSetting|GetSetting)$|^(windows defender|nvidia corporation|riot vanguard|faceit ac|razer synapse|Destrava/.*|Bearer .*)$')
for f in ['api.go', 'atualizar.go'] + sorted(glob.glob('motor/*.go')):
    if f.endswith('_test.go'): continue
    for l in open(f, encoding='utf-8'):
        if l.strip().startswith('//') or 'fmt.Fprint' in l: continue
        for t in re.findall(r'"((?:[^"\\]|\\.)*)"', l):
            t = t.replace('\\"', '"')
            if FORA.match(t) or '\\' in t or '$Error' in t or 'http' in t: continue
            if re.search(r'[A-Za-zÀ-ú]{2,}[,:;.]? [A-Za-zÀ-ú]', t) or re.search(r'[à-ú]', t) or f.startswith('motor') and re.match(r'^[A-Z][a-zà-ú]{2,}\.?$', t) or re.match(r'^%', t) and re.search('[a-z]{4}', t): add(t)
p = json.load(open('perfis/perfis.json', encoding='utf-8'))
for d in p['drivers'].values():
    for a in d['avisos']: add(a['texto'])
add(p['banner']['texto']); add(p['banner']['botao'])
if '--lista' in sys.argv:
    print('\n'.join(achados)); sys.exit()
ruim = 0
for f in sorted(glob.glob('ui/idiomas/*.json')):
    d = json.load(open(f, encoding='utf-8'))
    for k in achados:
        if k not in d: print(f, 'falta:', k); ruim = 1
    for k, v in d.items():
        if k not in achados: print(f, 'sobra:', k); ruim = 1
        elif k.count('{}') != v.count('{}'): print(f, 'com {} diferentes:', k); ruim = 1
        elif not v.strip(): print(f, 'vazio:', k); ruim = 1
sys.exit(ruim)
