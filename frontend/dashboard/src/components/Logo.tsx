import vernonLogo from '../assets/vernoncorp-logo.png'

// VernonCorp logo for the sidebar and the sign-in screen. Same shape as the ui1 template's Logo.
export default function Logo({ height = 28 }: { height?: number }) {
  return <img className="logo" src={vernonLogo} alt="VernonCorp" height={height} />
}
