export interface Location { latitude: number; longitude: number }
export interface ReadingPoint { timestamp: string; temperature_c: number; humidity_pct: number }
export interface Device { device_id: string; location: Location; first_seen: string; last_seen: string; latest: ReadingPoint | null }
export interface DevicesResponse { devices: Device[] }
export interface ReadingsResponse { device_id: string; from: string; to: string; readings: ReadingPoint[] }
export interface LiveReading extends ReadingPoint { device_id: string; location: Location }
export interface LiveEvent { type: 'reading'; data: LiveReading }

 