import tampilnoLogo from '../assets/tampilno-logo.png'

// TAMPILNO logo for the sidebar and the sign-in screen. The image already holds the name, so no text is shown next to it.
export default function Logo({ height = 28 }: { height?: number }) {
  return <img className="logo" src={tampilnoLogo} alt="TAMPILNO" height={height} />
}
