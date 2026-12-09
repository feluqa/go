import React from 'react'

type Point = Record<string, string | number | null | undefined>
type Series = { dataKey: string; label?: string; color?: string }
type Props = { node: { kind: string; name?: string; options?: Record<string, any> } }
const palette = ['#2563eb', '#16a34a', '#ea580c', '#9333ea', '#dc2626', '#0891b2']

export function Chart({ node }: Props) {
  const options = node.options ?? {}
  const data = (options.data ?? []) as Point[]
  const series = (options.series?.length ? options.series : Object.keys(data[0] ?? {}).filter((key) => key !== options.xKey).map((dataKey) => ({ dataKey }))) as Series[]
  const width = 720
  const height = Math.max(180, Math.min(600, Number(options.height ?? 280)))
  const pad = { top: 20, right: 20, bottom: 40, left: 46 }
  const plotWidth = width - pad.left - pad.right
  const plotHeight = height - pad.top - pad.bottom
  const values = data.flatMap((row) => series.map((item) => Number(row[item.dataKey] ?? 0))).filter(Number.isFinite)
  const min = Math.min(0, ...values)
  const max = Math.max(1, ...values)
  const x = (index: number) => pad.left + (data.length <= 1 ? plotWidth / 2 : index * plotWidth / (data.length - 1))
  const y = (value: unknown) => pad.top + (max - Number(value ?? 0)) / (max - min || 1) * plotHeight
  const chartType = node.kind.slice('chart:'.length)
  return <section className="fu-chart" aria-label={String(options.title ?? node.name ?? 'Chart')}>
    {(options.title || options.description) && <header><strong>{options.title ?? node.name}</strong>{options.description && <p>{options.description}</p>}</header>}
    {data.length === 0 ? <p>No chart data.</p> : <svg viewBox={`0 0 ${width} ${height}`} role="img" aria-label={`${chartType} chart`}>
      {[0, .25, .5, .75, 1].map((fraction) => { const gy = pad.top + plotHeight * fraction; const value = max - (max - min) * fraction; return <g key={fraction}><line x1={pad.left} x2={width - pad.right} y1={gy} y2={gy} stroke="currentColor" opacity=".15" /><text x={pad.left - 6} y={gy + 4} textAnchor="end">{Number(value.toPrecision(3))}</text></g> })}
      {series.map((item, si) => {
        const color = item.color ?? palette[si % palette.length]
        if (chartType === 'bar') return data.map((row, index) => { const group = plotWidth / Math.max(1, data.length); const barW = Math.min(32, group / series.length * .72); const barX = x(index) - group / 2 + si * (barW + 2) + (group - (barW * series.length + 2 * (series.length - 1))) / 2; const top = y(row[item.dataKey]); return <rect key={`${item.dataKey}-${index}`} x={barX} y={top} width={barW} height={Math.max(1, pad.top + plotHeight - top)} fill={color}><title>{`${item.label ?? item.dataKey}: ${row[item.dataKey]}`}</title></rect> })
        const path = data.map((row, index) => `${index ? 'L' : 'M'} ${x(index)} ${y(row[item.dataKey])}`).join(' ')
        const area = `${path} L ${x(data.length - 1)} ${pad.top + plotHeight} L ${x(0)} ${pad.top + plotHeight} Z`
        return <g key={item.dataKey}>{chartType === 'area' && <path d={area} fill={color} opacity=".2" />}<path d={path} fill="none" stroke={color} strokeWidth="3" />{data.map((row, index) => <circle key={index} cx={x(index)} cy={y(row[item.dataKey])} r="3.5" fill={color}><title>{`${item.label ?? item.dataKey}: ${row[item.dataKey]}`}</title></circle>)}</g>
      })}
      {data.map((row, index) => <text key={index} x={x(index)} y={height - 10} textAnchor="middle">{String(row[options.xKey ?? 'label'] ?? index + 1).slice(0, 12)}</text>)}
    </svg>}
    <div className="fu-chart-legend">{series.map((item, index) => <span key={item.dataKey}><i style={{ background: item.color ?? palette[index % palette.length] }} />{item.label ?? item.dataKey}</span>)}</div>
  </section>
}
