import tampilnoLogo from '../assets/tampilno-logo.webp';
import tampilnoLogoLight from '../assets/tampilno-logo-light.webp';

// TAMPILNO logo for the sidebar and the sign-in screens. The image already holds the name, so no text is shown next to it.
// tone="light" is the same logo with white text, for dark backgrounds.
// The height is also set inline: the CSS reset (preflight) sets img height to auto, which would win over the height attribute.
export default function Logo({ height = 30, tone = 'dark' }: { height?: number; tone?: 'dark' | 'light' }) {
  return <img className="logo" src={tone === 'light' ? tampilnoLogoLight : tampilnoLogo} alt="TAMPILNO" height={height} style={{ height }} />;
}
