import tampilnoLogo from '../assets/tampilno-logo.webp';

// TAMPILNO logo for the sidebar and the sign-in screen. The image already holds the name, so no text is shown next to it.
// The height is also set inline: the CSS reset (preflight) sets img height to auto, which would win over the height attribute.
export default function Logo({ height = 30 }: { height?: number }) {
  return <img className="logo" src={tampilnoLogo} alt="TAMPILNO" height={height} style={{ height }} />;
}
