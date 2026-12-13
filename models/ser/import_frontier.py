"""Refresh the SER-only HTML data block from a directory of Ghostbench JSON.

Usage: python3 import_frontier.py DIRECTORY
Name each run <Lenovo result stem>.<1|2|3>.json. The HTML holds the public
measurements. Full completions and local machine details stay with the operator.
"""
import json
from pathlib import Path
import statistics
import sys

HERE = Path(__file__).resolve().parent
OLD = HERE.parent / 'ghostbench' / 'results'
PAGE = HERE / 'frontier.html'
PROBES = 'extract threshold fields refuse no_confab brevity typos percent triage selfhood'.split()
MODELS = {
    'minicpm5-2b': 'MiniCPM5 2B',
    'granite-4.1-3b': 'Granite 4.1 3B',
    'qwen3-1.7b': 'Qwen3 1.7B',
    'lfm2-2.6b': 'LFM2 2.6B',
    'hunyuan-1.8b': 'Hunyuan 1.8B',
    'qwen3.5-2b': 'Qwen3.5 2B',
    'glm-edge-1.5b': 'GLM Edge 1.5B',
    'exaone-4.0-1.2b': 'EXAONE 4.0 1.2B',
    'index-1.9b': 'Index 1.9B',
    'granite-4.2-3b': 'Granite 4.2 3B',
    'ds-r1-qwen-1.5b': 'DS R1 Qwen 1.5B',
    'g42-t07-think': 'Granite 4.2 tuned',
}


def read(path, grammar):
    data = json.loads(path.read_text(encoding='utf-8'))
    rows = data['probes']
    assert [p['probe'] for p in rows] == PROBES, path
    assert data['w_total'] == 20 and data['retries'] == 2
    assert bool(data['grammar']) == grammar
    assert not any('error' in p for p in rows), path
    passed = [p['probe'] for p in rows if p['ok']]
    assert sum(data['weights'][p] for p in passed) == data['wscore']
    assert len(passed) == data['score']
    speeds = [p['eff_tg_tok_s'] for p in rows]
    assert all(v and v > 0 for v in speeds)
    assert statistics.median_high(speeds) == data['median_eff_tg_tok_s']
    # The older archive predates explicit void flags.
    marks = ''.join('?' if p.get('void') or not p['answer'].strip()
                    else '+' if p['ok'] else '-' for p in rows)
    return dict(rate=data['median_eff_tg_tok_s'], marks=marks,
                points=None if '?' in marks else data['wscore'],
                attempts=[p['attempts'] for p in rows],
                speeds=[round(v, 4) for v in speeds])


def collect(root):
    records = []
    for tag, name in MODELS.items():
        for mode in ('free', 'grammar'):
            key = f'{tag}.{mode}'
            baseline = OLD / f'{key}.json'
            if not baseline.exists():
                continue
            grammar = mode == 'grammar'
            runs = [read(root / f'{key}.{i}.json', grammar) for i in range(1, 4)]
            records.append(dict(name=name, mode=mode, old=read(baseline, grammar), runs=runs))
    assert len(records) == 17
    return records


if __name__ == '__main__':
    result = collect(Path(sys.argv[1]))
    header, separator, rest = PAGE.read_text(encoding='utf-8').partition('/* DATA START */')
    _, footer = rest.split('/* DATA END */')
    text = '[\n' + ',\n'.join(json.dumps(r, allow_nan=False) for r in result) + '\n]'
    PAGE.write_text(header + separator + '\n' + text + '\n/* DATA END */' + footer,
                    encoding='utf-8')
