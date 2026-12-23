// Turns the plain English tests (tests/**/*.feature) into Mermaid diagrams in
// one Markdown file, drawn the same way as playbill.js
// (github.com/clutchlabsapp/playbill) draws Playwright tests:
//   - each folder is a top heading, each feature a heading under it, and each
//     scenario a heading with its own diagram; a contents list links to them
//   - each kind of action has its own color and shape (see TYPES): logging
//     in, setting up test data, opening a page, clicking, filling in a form,
//     and saving or deleting; checks (Then sentences) are green rounded boxes
//   - a sentence about "every", "each" or "any" of something is a loop: a
//     dashed amber box with an arrow back round
//   - a sentence ending "... if <something>" is a choice: a dashed box
//     labelled with the condition
//   - a scenario run once for each row of examples says so in its heading
//   - each diagram runs from Start to Pass, wrapping onto new rows
// Background sentences come first in every scenario of their feature.
//
// Usage:  node scripts/diagrams.js [folder of .feature files] [output file]
const fs = require('fs');
const path = require('path');

const STYLE = {
  action: 'fill:#EEEDFE,stroke:#534AB7,color:#3C3489',
  check: 'fill:#E1F5EE,stroke:#0F6E56,color:#085041',
  ends: 'fill:#FFFFFF,stroke:#534AB7,color:#333333',
  test: 'fill:#F1F1EF,stroke:#C8C8C8,color:#333333',
  loop: 'fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806',
  branch: 'fill:#FFFFFF,stroke:#888780,stroke-dasharray:5 4,color:#333333',
  arrow: 'stroke:#555555,color:#333333',
  turn: 'fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333',
};
const STEPS_PER_ROW = 6;   // Start and Pass count as steps

// The kinds of action, matched on the sentence in order. Each has a color
// and a shape ("[x]" box, "[/x/]" slanted box, "[[x]]" box with side bars,
// "{{x}}" six-sided box, "[(x)]" drum, ">x]" flag). Then sentences are checks.
const TYPES = [
  { kind: 'login', name: 'Log in', open: '{{', close: '}}', style: 'fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A',
    match: /^I (am logged in|log in) as /, example: 'I am logged in as ...' },
  { kind: 'setup', name: 'Set up test data', open: '[(', close: ')]', style: 'fill:#FAEEDA,stroke:#854F0B,color:#633806',
    match: /^(a new |the student (left|has) |I create a )/, example: 'a new Riverside student' },
  { kind: 'go', name: 'Open a page', open: '>', close: ']', style: 'fill:#E6F1FB,stroke:#185FA5,color:#0C447C',
    match: /^I (open the|go to the|reload the page)/, example: 'I open the ... page' },
  { kind: 'clicks', name: 'Click', open: '[', close: ']', style: STYLE.action,
    match: /^I (click|edit the)/, example: 'I click "..."' },
  { kind: 'form', name: 'Fill in a form', open: '[/', close: '/]', style: 'fill:#FBEAF0,stroke:#993556,color:#72243E',
    match: /^(I (fill|choose|enter|answer|search|clear|add the next)|in the ".*" follow-up I choose)/, example: 'I fill in: ...' },
  { kind: 'save', name: 'Save or delete', open: '[[', close: ']]', style: 'fill:#FCEBEB,stroke:#A32D2D,color:#791F1F',
    match: /^I (save|confirm|remove|take)/, example: 'I save' },
];
const CHECK = { kind: 'chk', name: 'Check', open: '([', close: '])', style: STYLE.check, example: 'I see "..."' };

/** The type of a sentence: a check, one of TYPES, or a plain click-style action. */
function typeOf(kind, text) {
  if (kind === 'chk') return CHECK;
  return TYPES.find(t => t.match.test(text)) || TYPES.find(t => t.kind === 'clicks');
}

// ---------- reading .feature files ----------

const cells = line => line.trim().replace(/^\||\|$/g, '').split('|').map(c => c.trim());

function readFeature(file) {
  const feature = { title: path.basename(file), background: [], scenarios: [] };
  let steps = null;          // where sentences go now
  let scenario = null;
  let inExamples = false;
  let lastKind = 'act';
  for (const raw of fs.readFileSync(file, 'utf8').split('\n')) {
    const line = raw.trim();
    let m;
    if (!line || line.startsWith('#') || line.startsWith('@')) continue;
    if ((m = line.match(/^Feature:\s*(.*)$/))) feature.title = m[1];
    else if (/^Background:/.test(line)) { steps = feature.background; inExamples = false; }
    else if ((m = line.match(/^Scenario(?: Outline| Template)?:\s*(.*)$/))) {
      scenario = { title: m[1], steps: [], examples: [] };
      feature.scenarios.push(scenario);
      steps = scenario.steps;
      inExamples = false;
    } else if (/^(Examples|Scenarios):/.test(line)) inExamples = true;
    else if ((m = line.match(/^(Given|When|Then|And|But|\*)\s+(.*)$/))) {
      const word = m[1];
      if (word === 'Given' || word === 'When') lastKind = 'act';
      if (word === 'Then') lastKind = 'chk';
      steps.push({ word, kind: lastKind, text: m[2], table: [] });
    } else if (line.startsWith('|')) {
      if (inExamples) scenario.examples.push(cells(line));
      else if (steps && steps.length) steps[steps.length - 1].table.push(cells(line));
    }
  }
  return feature;
}

// ---------- turning sentences into diagram steps ----------

/** One sentence as a step: an action or check, a loop round one, or a choice. */
const FORM_TEXT_LIMIT = 50;

/** Cut text longer than `limit` characters (line breaks not counted) and end it with "…". */
function shorten(lines, limit) {
  const out = [];
  let left = limit;
  for (const line of lines) {
    if (line.length > left) { out.push(line.slice(0, left).trimEnd() + '…'); break; }
    out.push(line);
    left -= line.length;
  }
  return out;
}

function stepFor(s) {
  const type = typeOf(s.kind, s.text);
  let lines = [`${s.word} ${s.text}`, ...s.table.map(r => r.join(': '))];
  if (type.kind === 'form') lines = shorten(lines, FORM_TEXT_LIMIT);   // form steps stay short
  const text = lines.join('<br>');
  const plain = s.text.replace(/"[^"]*"/g, '""');   // ignore words inside quotes
  let m;
  if ((m = s.text.match(/^(.*\S) if (.+)$/)) && !/"[^"]*$/.test(m[1])) {
    return { kind: 'if', text: `If ${m[2]}`, steps: [{ kind: 'leaf', type, text: `${s.word} ${m[1]}` }] };
  }
  if ((m = plain.match(/\b(every|each|any) (.+?)(?= with\b| opens\b|,|:|$)/))) {
    return { kind: 'loop', text: `for ${m[1]} ${m[2]}`, again: 'next', steps: [{ kind: 'leaf', type, text }] };
  }
  return { kind: 'leaf', type, text };
}

// ---------- writing the Mermaid text ----------

const esc = t => String(t).replace(/"/g, '#quot;');
function leaf(id, decl) { return { in: id, out: id, lines: [decl] }; }

function shapeFor(st, sid, styles) {
  if (st.kind === 'leaf') return leaf(sid, `${sid}${st.type.open}"${esc(st.text)}"${st.type.close}:::${st.type.kind}`);
  const inner = st.steps.map((x, i) => shapeFor(x, `${sid}_${i}`, styles));
  const first = inner[0], last = inner[inner.length - 1];
  if (st.kind === 'loop') {
    styles.push(`style ${sid} ${STYLE.loop}`);
    return {
      in: first.in, out: last.out,
      lines: [`subgraph ${sid}["↻ ${esc(st.text)}"]`, ...chainLines(sid, inner, styles),
        `${last.out} -->|"${esc(st.again)}"| ${first.in}`, 'end'],
    };
  }
  styles.push(`style ${sid} ${STYLE.branch}`);
  return { in: sid, out: sid, lines: [`subgraph ${sid}["${esc(st.text)}"]`, ...chainLines(sid, inner, styles), 'end'] };
}

function chainLines(id, shapes, styles) {
  const join = row => [...row.flatMap(s => s.lines), ...row.slice(1).map((s, i) => `${row[i].out} --> ${s.in}`)];
  if (shapes.length <= STEPS_PER_ROW) return ['direction LR', ...join(shapes)];
  const lines = ['direction TB'];
  const rowIds = [];
  for (let i = 0, r = 0; i < shapes.length; i += STEPS_PER_ROW, r++) {
    const row = shapes.slice(i, i + STEPS_PER_ROW);
    if (i + STEPS_PER_ROW < shapes.length) row.push(leaf(`${id}_turn${r}`, `${id}_turn${r}(("↴")):::turn`));
    const rid = `${id}_r${r}`;
    lines.push(`subgraph ${rid}[" "]`, 'direction LR', ...join(row), 'end');
    styles.push(`style ${rid} fill:none,stroke:none`);
    rowIds.push(rid);
  }
  lines.push(rowIds.join(' ~~~ '));
  return lines;
}

function renderDiagram(steps) {
  const out = ['```mermaid', '%%{init: {"theme": "default"}}%%', 'flowchart TB', ...classDefs()];
  const styles = [];
  const shapes = [leaf('T_s', 'T_s((Start)):::ends'), ...steps.map((st, i) => shapeFor(st, `T_${i}`, styles)),
    leaf('T_e', 'T_e((Pass)):::ends')];
  out.push('subgraph T[" "]', ...chainLines('T', shapes, styles), 'end');
  styles.push(`style T ${STYLE.test}`);
  out.push(...styles, `linkStyle default ${STYLE.arrow}`, '```');
  return out.join('\n');
}

function classDefs() {
  return [...[...TYPES, CHECK].map(t => `classDef ${t.kind} ${t.style}`),
    `classDef ends ${STYLE.ends}`, `classDef turn ${STYLE.turn}`];
}

/** A key showing each kind of step, for the top of the file. */
function renderKey() {
  const items = [...TYPES, CHECK].map((t, i) => `K${i}${t.open}"${esc(`${t.name}<br><i>${t.example}</i>`)}"${t.close}:::${t.kind}`);
  const allItems = [...items.map(i => i.split(/[^\w]/)[0]), 'K_loop', 'K_if'];
  let connections = []
  while(allItems.length > 3) {
    connections.push( allItems.splice(0,3).join(' ~~~ '));
  }
  connections.push(allItems.join(' ~~~ '));
  return ['```mermaid', '%%{init: {"theme": "default"}}%%', 'flowchart LR', ...classDefs(), ...items,
    `K_loop["↻ a loop: for every ..."]`, `K_if["If ... (a choice)"]`,
    ...connections,
    `style K_loop ${STYLE.loop}`, `style K_if ${STYLE.branch}`, '```'].join('\n');
}

// ---------- the Markdown file ----------

function makeLinker() {
  const seen = {};
  return text => {
    const base = text.toLowerCase().trim().replace(/[^\p{L}\p{N}\s_-]/gu, '').replace(/\s/g, '-');
    if (base in seen) return `${base}-${++seen[base]}`;
    seen[base] = 0;
    return base;
  };
}

function findFeatures(dir) {
  let out = [];
  for (const e of fs.readdirSync(dir, { withFileTypes: true })) {
    const p = path.join(dir, e.name);
    if (e.isDirectory()) out = out.concat(findFeatures(p));
    else if (e.name.endsWith('.feature')) out.push(p);
  }
  return out.sort();
}

function main() {
  const folder = process.argv[2] || 'tests';
  const outFile = process.argv[3] || 'test-diagrams.md';
  const files = findFeatures(folder);
  if (!files.length) { console.error(`No .feature files found in ${folder}`); process.exit(1); }

  const groups = new Map();
  for (const file of files) {
    const rel = path.relative(path.dirname(path.resolve(folder)), path.dirname(path.resolve(file)));
    const label = rel.split(path.sep).join('/');
    if (!groups.has(label)) groups.set(label, []);
    groups.get(label).push(readFeature(file));
  }

  const out = [];
  const toc = [];
  const heading = (level, title) => { toc.push({ level, title }); out.push(`${'#'.repeat(level)} ${title}`, ''); };
  let diagrams = 0;
  for (const [label, features] of groups) {
    heading(1, label);
    for (const f of features) {
      heading(2, f.title);
      for (const sc of f.scenarios) {
        let title = sc.title;
        if (sc.examples.length > 1) {
          const [head, ...rows] = sc.examples;
          const each = head.map((h, i) => `${h} in ${rows.map(r => `'${r[i]}'`).join(', ')}`).join('; ');
          title += ` (↻ for each ${each})`;
        }
        heading(3, title);
        out.push(renderDiagram([...f.background, ...sc.steps].map(stepFor)), '');
        diagrams++;
      }
    }
  }
  const link = makeLinker();
  link('Contents');
  const contents = toc.map(e => `${'  '.repeat(e.level - 1)}- [${e.title.replace(/([[\]])/g, '\\$1')}](#${link(e.title)})`);
  fs.writeFileSync(outFile, ['## Key', '', renderKey(), '', '## Contents', '', ...contents, '', ...out].join('\n'));
  console.log(`Wrote ${outFile} from ${files.length} file(s) in ${groups.size} folder(s), ${diagrams} diagram(s).`);
}

main();
