#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""Gather candidate species offline inputs, never run by the game.

Run with an empty scratch directory as the only argument. Retain the cache
to resume. Only country, date and taxonomic evidence are required here.
An empty field means unknown. No guessed habitat, rarity or hours.
"""
import csv
import http.client
import datetime
import hashlib
import json
import re
import sys
import time
import urllib.error
import urllib.parse
import urllib.request
import zipfile
from pathlib import Path

COL = 'https://api.checklistbank.org/dataset/317052'
CHECKSUM = '9a413977ab8705be6e38064ceaac803d27331da52537dd7edcf1e850f16fe8fc'
SOURCES = [
    ('ca', 'f9a70dab-004b-45ad-90cb-24d8ff645b44', 'CAN',
     'https://orphans.gbif.org/CA/f9a70dab-004b-45ad-90cb-24d8ff645b44.61.zip',
     'ae27638137acd25c0901f256ecf2a1674e14478e2ba40172438a409f71a6d898'),
    ('cr', '3e9817c1-8302-4955-87e3-a408db0ea379', 'CR',
     'https://orphans.gbif.org/CR/3e9817c1-8302-4955-87e3-a408db0ea379.zip',
     'af74129482598d4517ca8635263f1d83494bae64751f08e08009a5f11f47a2e4'),
]
ZERO = 'http://creativecommons.org/publicdomain/zero/1.0/legalcode'


def fetch(path, url, digest=None):
    for attempt in range(5):
        try:
            return download(path, url, digest)
        except urllib.error.HTTPError as exc:
            if exc.code not in (429, 500, 502, 503, 504) or attempt == 4:
                raise
            time.sleep(max(int(exc.headers.get('Retry-After', 0)), 5 * 2**attempt))
        except (http.client.IncompleteRead, TimeoutError, urllib.error.URLError, ConnectionError):
            if attempt == 4:
                raise
            time.sleep(5 * 2**attempt)


def download(path, url, digest=None):
    if not path.exists():
        temp = path.with_suffix('.part')
        request = urllib.request.Request(url, headers={
            'User-Agent': 'SlopTownSpeciesCatalog/1.0 (offline educational species list)'})
        with urllib.request.urlopen(request, timeout=120) as source, temp.open('wb') as dest:
            while chunk := source.read(1024 * 1024):
                dest.write(chunk)
        temp.replace(path)
    if digest:
        h = hashlib.sha256()
        with path.open('rb') as f:
            while data := f.read(1024 * 1024):
                h.update(data)
        if h.hexdigest() != digest:
            raise ValueError(f'Archive changed, review source and licence first: {path}')
    return path


def one_month(date):
    """Keep a dated specimen or an interval entirely within one month."""
    start, _, end = date.partition('/')
    if end and len(end) == 5:
        end = start[:5] + end
    if end and len(end) == 2:
        end = start[:8] + end
    try:
        first = datetime.date.fromisoformat(start)
        last = datetime.date.fromisoformat(end or start)
    except ValueError:
        return False
    return first <= last and (first.year, first.month) == (last.year, last.month)


def occurrences(folder):
    best = {}
    for short, key, country, url, digest in SOURCES:
        meta = json.loads(fetch(folder / (short + '.json'),
                                'https://api.gbif.org/v1/dataset/' + key).read_bytes())
        if meta['license'] != ZERO or meta['key'] != key:
            raise ValueError('Dataset licence or identifier changed')
        with zipfile.ZipFile(fetch(folder / (short + '.zip'), url, digest)) as archive:
            if ZERO.encode() not in archive.read('eml.xml'):
                raise ValueError('Missing CC0 declaration')
            with archive.open('occurrence.txt') as stream:
                header = next(stream).decode().strip().split('\t')
                for raw in stream:
                    cells = raw.rstrip(b'\r\n').decode().split('\t')
                    if len(cells) != len(header):
                        continue
                    r = dict(zip(header, cells))
                    if (r['license'] != ZERO or r['countryCode'] != country
                            or r['class'] not in ('Insecta', 'Arachnida')
                            or r.get('identificationQualifier') or not r['occurrenceID']):
                        continue
                    name = r['genus'] + ' ' + r['specificEpithet']
                    if r['specificEpithet'] in ('sp', 'spp', 'indet') or not re.fullmatch('[A-Z][a-z]+ [a-z]+', name):
                        continue
                    if (not (r['scientificName'] + ' ').startswith(name + ' ')
                            or r['infraspecificEpithet']):
                        continue
                    date = r['eventDate']
                    if not one_month(date):
                        continue
                    evidence = dict(dataset=key, observation=r['occurrenceID'],
                                    country=country, date=date, group=r['class'], habitat=r.get('habitat', ''),
                                    hour=r.get('eventTime', ''))
                    score = lambda row: (bool(row['habitat']), bool(row['hour']))
                    if name not in best or score(evidence) > score(best[name]):
                        best[name] = evidence
    return best


def accepted(folder, seen):
    meta = json.loads(fetch(folder / 'col.json', COL).read_bytes())
    if meta['license'] != 'cc by' or meta['doi'] != '10.48580/dgzzv':
        raise ValueError('Review Catalogue of Life edition')
    names = {}
    with zipfile.ZipFile(fetch(folder / 'col.zip', COL + '/export.zip?format=ColDP', CHECKSUM)) as z:
        with z.open('NameUsage.tsv') as stream:
            for raw in stream:
                row = raw.decode().split('\t')
                if row[2:4] == ['accepted', 'species'] and row[4] in seen:
                    names.setdefault(row[4], []).append(row[0])
    return {ids[0]: name for name, ids in names.items() if len(ids) == 1}


def statements(folder, ids):
    query = ('SELECT ?col ?taxon ?name ?parent ?genus ?common WHERE { VALUES ?col { '
             + ' '.join(map(json.dumps, ids)) +
             ' } ?taxon wdt:P10585 ?col ; wdt:P225 ?name ; wdt:P171 ?parent . '
             '?parent wdt:P225 ?genus . OPTIONAL { ?taxon wdt:P1843 ?common . '
             'FILTER(LANG(?common)="en") } }')
    page = folder / (hashlib.sha256(query.encode()).hexdigest() + '.json')
    if not page.exists():
        time.sleep(2)
    url = 'https://query.wikidata.org/sparql?' + urllib.parse.urlencode({
        'query': query, 'format': 'json'})
    for result in json.loads(fetch(page, url).read_bytes())['results']['bindings']:
        yield {k: v['value'] for k, v in result.items()}


def gather(folder):
    folder.mkdir(parents=True, exist_ok=True)
    cache = folder / 'grouped.json'
    if not cache.exists():
        seen = occurrences(folder)
        names = accepted(folder, seen)
        cache.write_text(json.dumps([seen, names]))
    else:
        seen, names = json.loads(cache.read_text())
    ids = sorted(names)
    print(len(names), 'unique accepted names with dated evidence', flush=True)
    with (folder / 'candidates.jsonl').open('w', encoding='utf-8') as out:
        for i in range(0, len(ids), 200):
            batch = {}
            for row in statements(folder, ids[i:i+200]):
                key = row['col']
                if names.get(key) != row['name'] or row['genus'] != row['name'].split()[0]:
                    continue
                row.update(seen[names[key]])
                if key not in batch or row.get('common', '') > batch[key].get('common', ''):
                    batch[key] = row
            for key in sorted(batch):
                print(json.dumps(batch[key], sort_keys=True), file=out)
            out.flush()


def write_table(folder):
    # Keep only short habitat categories and real clock readings. Some
    # archives use eventTime to store a second date or a free-text note.
    unique = set()
    output = folder / 'evidence.tsv'
    with (folder / 'candidates.jsonl').open(encoding='utf-8') as source, output.open(
            'w', newline='', encoding='utf-8') as dest:
        writer = csv.writer(dest, delimiter='\t', lineterminator='\n')
        writer.writerow('col taxon parent scientific common country occurrence date habitat time group'.split())
        for line in source:
            r = json.loads(line)
            taxon, parent = (r[k].rsplit('/', 1)[-1] for k in ('taxon', 'parent'))
            if not all(re.fullmatch('Q[0-9]+', v) for v in (taxon, parent)):
                continue
            if taxon in unique:
                continue
            unique.add(taxon)
            common = r.get('common', '')
            if not common.isprintable() or not common[:1].isalpha():
                common = ''
            habitat = r['habitat'].strip()
            if not re.fullmatch('[a-zA-Z -]{1,32}', habitat):
                habitat = ''
            hour = r['hour']
            if not re.fullmatch('(?:[01][0-9]|2[0-3]):[0-5][0-9](?::[0-5][0-9])?', hour):
                hour = ''
            writer.writerow([r['col'], taxon, parent, r['name'], common, r['country'],
                             r['observation'], r['date'], habitat, hour, r.get('group', '')])
    print(len(unique), 'taxa in', output)


if __name__ == '__main__':
    destination = Path(sys.argv[1])
    gather(destination)
    write_table(destination)
