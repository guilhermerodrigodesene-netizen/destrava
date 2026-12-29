"""Roda o núcleo no Windows de verdade do GitHub: liga, confere e desfaz."""
import json, subprocess, sys
def pedir(*p):
    r = subprocess.run([sys.argv[1]], input='\n'.join(m + ' ' + json.dumps(d) for m, d in p) + '\n', capture_output=True, text=True, encoding='utf-8', timeout=120)
    l = [json.loads(x) for x in r.stdout.splitlines() if x.startswith('{')]
    assert len(l) == len(p), r.stdout + r.stderr
    return l
[i, a] = pedir(('inicio', {}), ('avancado', {}))
print(json.dumps(i['ok']['sistema'], ensure_ascii=True))
ids = [x['id'] for x in a['ok']['ajustes'] if not x['feito'] and not x.get('travado')]
feitos = lambda r: {x['id'] for x in r['ok']['ajustes'] if x['feito']}
antes = feitos(a)
r = pedir(*[('alternar', {'id': k, 'ligar': True}) for k in ids], ('avancado', {}))
assert not [x for x in r if x['erro']], r
assert set(ids) <= feitos(r[-1]), set(ids) - feitos(r[-1])
r = pedir(('desfazer', {}), ('avancado', {}))
assert not [x for x in r[0]['ok'] if x.get('erro')], r[0]
assert feitos(r[1]) == antes, feitos(r[1]) ^ antes
r = pedir(('plano', {'modo': 'equilibrado', 'vrr': False}))
r = pedir(('aplicar', {'modo': 'equilibrado', 'vrr': False, 'ids': [x['id'] for x in r[0]['ok']]}), ('manterTela', {}), ('desfazer', {}))
assert not [x for x in r[0]['ok']['resultados'] if x.get('erro')], r[0]
print('tudo certo:', len(ids), 'opções ligadas e desfeitas')
