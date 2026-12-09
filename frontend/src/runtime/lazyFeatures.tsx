import React, { lazy } from 'react'
import { resolveFeluqaFeature } from 'virtual:feluqa/features'

function TableUnavailable() {
  return <div className="fu-unsupported" role="note"><strong>Table feature is not enabled</strong><p>Enable the optional tables feature and install its peer dependencies.</p></div>
}

function MediaUnavailable() {
  return <div className="fu-unsupported" role="note"><strong>Media feature is not enabled</strong><p>Enable the media feature in the Feluqa Vite plugin.</p></div>
}

function RichTextUnavailable() {
  return <div className="fu-unsupported" role="note"><strong>Rich text feature is not enabled</strong></div>
}

function ChartsUnavailable() {
  return <div className="fu-unsupported" role="note"><strong>Charts feature is not enabled</strong></div>
}

export const LazyTable = lazy(async () => {
  const feature = await resolveFeluqaFeature('tables') as { TableRenderer?: React.ComponentType<any> } | null
  return { default: feature?.TableRenderer ?? TableUnavailable }
})

export const LazyMediaLibrary = lazy(async () => {
  const feature = await resolveFeluqaFeature('media') as { MediaLibrary?: React.ComponentType<any> } | null
  return { default: feature?.MediaLibrary ?? MediaUnavailable }
})

export const LazyUploadField = lazy(async () => {
  const feature = await resolveFeluqaFeature('media') as { UploadField?: React.ComponentType<any> } | null
  return { default: feature?.UploadField ?? MediaUnavailable }
})

export const LazyRichText = lazy(async () => {
  const feature = await resolveFeluqaFeature('richtext') as { RichTextEditor?: React.ComponentType<any> } | null
  return { default: feature?.RichTextEditor ?? RichTextUnavailable }
})

export const LazyDisplayRichText = lazy(async () => {
  const feature = await resolveFeluqaFeature('richtext') as { DisplayRichText?: React.ComponentType<any> } | null
  return { default: feature?.DisplayRichText ?? RichTextUnavailable }
})

export const LazyChart = lazy(async () => {
  const feature = await resolveFeluqaFeature('charts') as { Chart?: React.ComponentType<any> } | null
  return { default: feature?.Chart ?? ChartsUnavailable }
})
