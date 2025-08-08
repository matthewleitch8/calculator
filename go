import React, { useMemo, useState } from "react";
import Papa from "papaparse";
import { Card, CardContent } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Select, SelectTrigger, SelectContent, SelectItem, SelectValue } from "@/components/ui/select";
import { Textarea } from "@/components/ui/textarea";

// NOTE: This app does NOT hard‑code official Ogden numbers.
// Paste the CSV from the official Ogden 8 workbook (a sheet where first column=Age, other columns=discount rates)
// or point to a CSV URL with CORS enabled. The tool will perform bilinear interpolation.

export default function App() {
  const [sex, setSex] = useState("M");
  const [age, setAge] = useState(34.5);
  const [discount, setDiscount] = useState(2.5);
  const [csvText, setCsvText] = useState(DEMOCSV.trim());
  const [csvUrl, setCsvUrl] = useState("");
  const [status, setStatus] = useState("");

  const { ages, rates, table } = useMemo(() => parseCsv(csvText), [csvText]);
  const multiplier = useMemo(() =>
    (ages.length && rates.length && table.length)
      ? bilinear(ages, rates, table, age, discount)
      : NaN
  , [ages, rates, table, age, discount]);

  async function fetchCsv() {
    if (!csvUrl) return;
    try {
      setStatus("Fetching…");
      const res = await fetch(csvUrl);
      if (!res.ok) throw new Error(`HTTP ${res.status}`);
      const text = await res.text();
      setCsvText(text);
      setStatus("Loaded CSV from URL ✔");
    } catch (e) {
      setStatus(`Fetch failed: ${e}`);
    }
  }

  const nearest = useMemo(() => nearestNeighborhood(ages, rates, table, age, discount), [ages, rates, table, age, discount]);

  return (
    <div className="min-h-screen bg-gray-50 p-6">
      <div className="max-w-4xl mx-auto grid gap-6">
        <h1 className="text-3xl font-semibold">📊 Ogden 8 Life Multiplier (client‑side)</h1>
        <p className="text-sm text-gray-600">Paste the relevant Ogden 8 sheet as CSV (first column = Age; headers for other columns are discount rates like 0, 0.5, 2.5). The app interpolates across age and rate. No data is uploaded to a server.</p>

        <Card className="shadow">
          <CardContent className="p-4 grid md:grid-cols-3 gap-4 items-end">
            <div>
              <Label>Sex</Label>
              <Select value={sex} onValueChange={setSex}>
                <SelectTrigger><SelectValue placeholder="M or F" /></SelectTrigger>
                <SelectContent>
                  <SelectItem value="M">M</SelectItem>
                  <SelectItem value="F">F</SelectItem>
                </SelectContent>
              </Select>
              <p className="text-xs text-gray-500 mt-2">(Only used to choose the correct sheet/data you paste.)</p>
            </div>
            <div>
              <Label>Age (years)</Label>
              <Input type="number" step="0.1" value={age} onChange={e=>setAge(Number(e.target.value))} />
            </div>
            <div>
              <Label>Discount rate (%)</Label>
              <Input type="number" step="0.1" value={discount} onChange={e=>setDiscount(Number(e.target.value))} />
            </div>
          </CardContent>
        </Card>

        <Card className="shadow">
          <CardContent className="p-4 grid gap-3">
            <Label>Ogden sheet CSV</Label>
            <Textarea rows={10} value={csvText} onChange={e=>setCsvText(e.target.value)} className="font-mono text-xs"/>
            <div className="grid md:grid-cols-3 gap-3 items-end">
              <div className="md:col-span-2">
                <Label>or fetch CSV from a URL (must allow CORS)</Label>
                <Input placeholder="https://…/ogden_table.csv" value={csvUrl} onChange={e=>setCsvUrl(e.target.value)} />
              </div>
              <div className="flex gap-2">
                <Button onClick={fetchCsv} className="w-full">Load from URL</Button>
                <Button variant="secondary" onClick={() => setCsvText(DEMOCSV.trim())}>Load demo</Button>
              </div>
            </div>
            {status && <p className="text-sm text-gray-700">{status}</p>}
            <small className="text-gray-500">CSV format: first column header must be <code>Age</code> (or similar); other columns must be numeric discount headers (e.g. <code>0</code>, <code>0.5</code>, <code>2.5</code>). Values are life multipliers.</small>
          </CardContent>
        </Card>

        <Card className="shadow">
          <CardContent className="p-4 grid gap-2">
            <div className="text-xl">Life multiplier: <span className="font-semibold">{Number.isFinite(multiplier) ? multiplier.toFixed(6) : "—"}</span></div>
            <div className="text-sm text-gray-600">Detected discount rates: {rates.length ? rates.join(", ")+" %" : "—"}</div>
          </CardContent>
        </Card>

        {nearest && (
          <Card className="shadow">
            <CardContent className="p-4">
              <h2 className="text-lg font-medium mb-2">Nearby grid values</h2>
              <div className="overflow-x-auto">
                <table className="min-w-full text-sm">
                  <thead>
                    <tr>
                      <th className="text-left p-2">Age↓ / Rate→</th>
                      {nearest.rates.map((r) => (
                        <th key={r} className="text-left p-2">{r}%</th>
                      ))}
                    </tr>
                  </thead>
                  <tbody>
                    {nearest.ages.map((a, ai) => (
                      <tr key={a} className="odd:bg-gray-50">
                        <td className="p-2">{a}</td>
                        {nearest.grid[ai].map((v, vi) => (
                          <td key={vi} className="p-2 font-mono">{Number.isFinite(v) ? v.toFixed(6) : ""}</td>
                        ))}
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </CardContent>
          </Card>
        )}

        <div className="text-xs text-gray-500">
          ⚠️ This tool performs interpolation over the grid you provide. For authoritative figures, always use the official Ogden 8 tables and your jurisdiction’s conventions (rounding, contingencies, split periods, etc.).
        </div>
      </div>
    </div>
  );
}

function parseCsv(text) {
  try {
    const parsed = Papa.parse(text.trim(), { header: true, skipEmptyLines: true });
    if (parsed.errors?.length) {
      console.warn(parsed.errors);
    }
    const rows = parsed.data;
    if (!rows?.length) return { ages: [], rates: [], table: [] };

    // Find age column ("Age" or first column)
    const cols = parsed.meta.fields || Object.keys(rows[0]);
    let ageKey = cols.find(c => String(c).toLowerCase().includes("age")) || cols[0];

    const agesRaw = rows.map(r => num(r[ageKey])).filter(v => Number.isFinite(v));
    const ages = Array.from(new Set(agesRaw)).sort((a,b)=>a-b);

    // Discount columns: numeric headers
    const rateKeys = cols.filter(c => c !== ageKey && Number.isFinite(numHeader(c)));
    const rates = rateKeys.map(numHeader).sort((a,b)=>a-b);

    // Build table[ageIndex][rateIndex]
    const table = ages.map(() => rates.map(() => NaN));
    const ageIndex = new Map(ages.map((a,i)=>[a,i]));
    const rateIndex = new Map(rates.map((r,i)=>[r,i]));

    for (const r of rows) {
      const a = num(r[ageKey]);
      if (!Number.isFinite(a)) continue;
      const ai = ageIndex.get(a);
      for (const key of rateKeys) {
        const dr = numHeader(key);
        const val = num(r[key]);
        if (Number.isFinite(val)) {
          table[ai][rateIndex.get(dr)] = val;
        }
      }
    }

    // Fill gaps along age then rate with linear interpolation
    for (let j=0;j<rates.length;j++) {
      const col = table.map(row=>row[j]);
      interpInPlace(col, ages);
      for (let i=0;i<ages.length;i++) table[i][j] = col[i];
    }
    for (let i=0;i<ages.length;i++) {
      const row = table[i].slice();
      interpInPlace(row, rates);
      table[i] = row;
    }

    return { ages, rates, table };
  } catch (e) {
    console.error(e);
    return { ages: [], rates: [], table: [] };
  }
}

function num(x){
  if (x===undefined||x===null) return NaN;
  const s = String(x).replace(/,/g, "").trim();
  const v = Number(s);
  return Number.isFinite(v)?v:NaN;
}
function numHeader(h){
  const m = String(h).match(/([-+]?\d+(?:\.\d+)?)/);
  return m?Number(m[1]):NaN;
}

function bilinear(ages, rates, table, age, rate){
  if (!ages.length || !rates.length) return NaN;
  const i1 = firstGE(ages, age); const i0 = Math.max(0, i1-1);
  const j1 = firstGE(rates, rate); const j0 = Math.max(0, j1-1);
  const a0=ages[i0], a1=ages[Math.min(i1, ages.length-1)];
  const r0=rates[j0], r1=rates[Math.min(j1, rates.length-1)];
  const Q11 = table[i0][j0];
  const Q21 = table[Math.min(i1, ages.length-1)][j0];
  const Q12 = table[i0][Math.min(j1, rates.length-1)];
  const Q22 = table[Math.min(i1, ages.length-1)][Math.min(j1, rates.length-1)];

  if (a0===a1 && r0===r1) return Q11;
  if (a0===a1) return lerp(Q11, Q12, frac(r0,r1,rate));
  if (r0===r1) return lerp(Q11, Q21, frac(a0,a1,age));

  const tA = frac(a0,a1,age);
  const tR = frac(r0,r1,rate);
  const R1 = lerp(Q11, Q21, tA);
  const R2 = lerp(Q12, Q22, tA);
  return lerp(R1, R2, tR);
}
function firstGE(arr, x){
  let lo=0, hi=arr.length;
  while (lo<hi){ const mid=(lo+hi>>>1); if (arr[mid] < x) lo=mid+1; else hi=mid; }
  return Math.min(lo, arr.length-1);
}
function lerp(a,b,t){ return a + (b-a)*(isFinite(t)?t:0); }
function frac(a,b,x){ return b!==a ? (x-a)/(b-a) : 0; }

function interpInPlace(vals, xs){
  // linear interpolate NaNs based on nearest defined
values
  const n=vals.length; let lastIdx=-1; let lastVal=NaN;
  for (let i=0;i<n;i++){
    if (Number.isFinite(vals[i])){ lastIdx=i; lastVal=vals[i]; break; }
  }
  if (lastIdx===-1) return; // all NaN
  // fill leading
  for (let i=0;i<lastIdx;i++) vals[i]=lastVal;
  let prevI=lastIdx, prevV=lastVal;
  for (let i=lastIdx+1;i<n;i++){
    if (Number.isFinite(vals[i])){ // interpolate between prevI..i
      const nextI=i, nextV=vals[i];
      for (let k=prevI+1;k<nextI;k++){
        const t=(xs[k]-xs[prevI])/(xs[nextI]-xs[prevI]);
        vals[k]=lerp(prevV,nextV,t);
      }
      prevI=nextI; prevV=nextV;
    }
  }
  // fill trailing
  for (let i=prevI+1;i<n;i++) vals[i]=prevV;
}

// Minimal demo CSV (fake numbers!), just to show structure.
const DEMOCSV = `Age,0,0.5,1.5,2.5\n0,75,72,69,65\n10,66,63,60,56\n20,57,54,51,48\n30,48,45,42,39\n40,39,36,33,30\n50,30,27,24,21\n60,22,20,18,16\n70,14,13,12,11\n80,7,6.5,6,5.5\n90,3,2.8,2.6,2.4`;
