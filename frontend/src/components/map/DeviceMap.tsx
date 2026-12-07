import { useCallback, useEffect, useMemo, useRef, useState, type RefObject } from 'react'
import { DomEvent, latLngBounds, type Map as LeafletMap } from 'leaflet'
import { MapContainer, TileLayer, useMap, useMapEvents } from 'react-leaflet'
import { Crosshair, Layers, Map as MapIcon, Minus, Plus, Maximize2, Minimize2 } from 'lucide-react'
import { useDashboardStore } from '../../store/dashboardStore'
import { isReporting } from '../../lib/telemetry'
import type { Device } from '../../types/telemetry'
import { AtlasImagery, AtlasLabels } from './Atlas'
import { DeviceMarker } from './DeviceMarker'
import { placeLabels } from './labelLayout'

type Props = { now: number; onSelect: (id: string) => void }

function fit(map: LeafletMap, devices: Device[]) {
  if (!devices.length) return
  const bounds = latLngBounds(devices.map((d) => [d.location.latitude, d.location.longitude]))
  map.fitBounds(bounds, { paddingTopLeft: [68, 69], paddingBottomRight: [68, 52], maxZoom: 7, animate: false })
}

function MapContents({ now, onSelect, street, onTileError, mapRef }: Props & {
  street: boolean; onTileError: () => void; mapRef: RefObject<LeafletMap | null>
}) {
  const map = useMap()
  const [view, setView] = useState(0)
  const [zoom, setZoom] = useState(map.getZoom())
  useEffect(() => { map.setMaxZoom(street ? 18 : 8) }, [map, street])
  const layer = useRef<HTMLDivElement>(null)
  const devices = useDashboardStore((s) => s.devices)
  const selected = useDashboardStore((s) => s.selectedId)

  const hasFit = useRef(false)
  useEffect(() => {
    if (!hasFit.current && devices.length) {
      fit(map, devices)
      hasFit.current = true
    }
  }, [map, devices])

  useEffect(() => {
    if (!selected) return
    const device = devices.find((item) => item.device_id === selected)
    if (device) map.flyTo([device.location.latitude, device.location.longitude], 10, { animate: true, duration: 0.8 })
  }, [map, selected])

  useEffect(() => {
    mapRef.current = map
    const observer = new ResizeObserver(() => {
      const before = map.getSize()
      map.invalidateSize({ pan: false })
      if (!before.equals(map.getSize())) map.invalidateSize({ pan: true })
    })
    observer.observe(map.getContainer())
    if (layer.current) DomEvent.disableClickPropagation(layer.current)
    return () => { observer.disconnect(); mapRef.current = null }
  }, [map, mapRef])

  const refresh = useCallback(() => setView((value) => value + 1), [])
  useMapEvents({ move: refresh, resize: refresh, zoom: refresh, zoomend: () => setZoom(map.getZoom()) })
  const pins = useMemo(() => {
    const size = map.getSize()
    const visible = devices.map((device) => ({ device, point: map.latLngToContainerPoint([device.location.latitude, device.location.longitude]) }))
      .filter(({ point }) => point.x >= 0 && point.x <= size.x && point.y >= 0 && point.y <= size.y)
    const positions = placeLabels(visible.map((p) => p.point), size.x, size.y)
    return visible.map((p, i) => ({ ...p, label: positions[i] }))
  }, [devices, map, view])

  return <>
    <AtlasImagery/>
    {street ? <TileLayer pane="streetTiles" url="https://tile.openstreetmap.org/{z}/{x}/{y}.png"
      maxNativeZoom={19} eventHandlers={{ tileerror: onTileError }}/> : <AtlasLabels view={view}/>}
    <div ref={layer} className="pin-layer">
      {pins.map(({ device, point, label }) => <DeviceMarker key={device.device_id} device={device} point={point} label={label}
        selected={selected === device.device_id} online={isReporting(device, now)} onSelect={onSelect}/>)}
    </div>
    <div className="map-zoom" ref={(element) => { if (element) DomEvent.disableClickPropagation(element) }}>
      <button type="button" aria-label="Zoom in" disabled={zoom >= map.getMaxZoom()} onClick={() => map.zoomIn()}><Plus size={16}/></button>
      <button type="button" aria-label="Zoom out" disabled={zoom <= map.getMinZoom()} onClick={() => map.zoomOut()}><Minus size={16}/></button>
    </div>
  </>
}

export function DeviceMap(props: Props) {
  const devices = useDashboardStore((s) => s.devices)
  const [street, setStreet] = useState(false)
  const [tileFailed, setTileFailed] = useState(false)
  const [fullscreen, setFullscreen] = useState(false)
  const mapCardRef = useRef<HTMLElement | null>(null)
  const mapRef = useRef<LeafletMap | null>(null)

  useEffect(() => {
    const syncFullscreen = () => setFullscreen(document.fullscreenElement === mapCardRef.current)
    document.addEventListener('fullscreenchange', syncFullscreen)
    return () => document.removeEventListener('fullscreenchange', syncFullscreen)
  }, [])

  const toggleFullscreen = useCallback(async () => {
    if (!mapCardRef.current) return
    if (document.fullscreenElement) await document.exitFullscreen()
    else await mapCardRef.current.requestFullscreen()
  }, [])

  const tileError = useCallback(() => { setStreet(false); setTileFailed(true) }, [])
  const makePane = useCallback((map: LeafletMap | null) => {
    if (map && !map.getPane('streetTiles')) map.createPane('streetTiles').style.zIndex = '430'
  }, [])

  return <section ref={mapCardRef} className={'card map-card' + (fullscreen ? ' map-fullscreen' : '')} id="sensor-map" aria-labelledby="map-title">
    <header className="card-heading"><div className="section-title"><MapIcon size={19}/><h2 id="map-title">Sensor map</h2></div>
      <button className="button" disabled={!devices.length} onClick={() => mapRef.current && fit(mapRef.current, devices)}>
        <Crosshair size={15}/>Fit sensors
      </button>
    </header>
    <div className="map-stage">
      <MapContainer ref={makePane} center={[22.8, 80.2]} zoom={4} minZoom={2} maxZoom={street ? 18 : 8}
        zoomSnap={0.25} zoomDelta={1} zoomAnimation={true} fadeAnimation={true}
        dragging={true} touchZoom={true} doubleClickZoom={true} scrollWheelZoom={true}
        boxZoom={true} keyboard={true} attributionControl={false} zoomControl={false}>
        <MapContents {...props} mapRef={mapRef} street={street} onTileError={tileError}/>
      </MapContainer>
      <div className="layer-switch" role="group" aria-label="Map layer"><Layers size={13}/>
        <button aria-pressed={!street} onClick={() => { setStreet(false); setTileFailed(false) }}>Atlas</button>
        <button aria-pressed={street} onClick={() => { setStreet(true); setTileFailed(false) }}>Street</button>
      </div>
      <button type="button" className="map-fullscreen-button" onClick={toggleFullscreen}
        aria-label={fullscreen ? 'Exit full screen' : 'Enter full screen'}>
        {fullscreen ? <Minimize2 size={15}/> : <Maximize2 size={15}/>}<span>{fullscreen ? 'Minimize' : 'Full screen'}</span>
      </button>
      {tileFailed && <div className="tile-notice" role="status">Street tiles unavailable · showing atlas</div>}
      <div className="map-credit">Map data · {street
        ? <a href="https://www.openstreetmap.org/copyright" target="_blank" rel="noreferrer">© OpenStreetMap contributors</a>
        : <a href="https://www.naturalearthdata.com/" target="_blank" rel="noreferrer">Natural Earth</a>}</div>
    </div>
    <div className="map-footer"><span><i className="dot green-dot"/>Reporting</span><span><i className="dot"/>Silent</span>
      <span className="map-instruction">Select a sensor to inspect its history</span>
    </div>
  </section>
}