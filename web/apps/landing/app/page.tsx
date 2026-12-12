import { Heading, Link, Stack, Text } from "@esplanade/ui";

import { SignupForm } from "./SignupForm";
import styles from "./page.module.css";

const githubUrl = "https://github.com/cheng-alvin/esplanade";

const features = [
  {
    title: "Files and photos",
    description: "Send directly to a nearby device, encrypted in transit, with no upload step.",
  },
  {
    title: "Clipboard",
    description: "Copy on one device and paste on another, across platforms.",
  },
  {
    title: "Device status",
    description: "See which devices are online and nearby before sending.",
  },
];

export default function Page() {
  return (
    <div className={styles.shell}>
      <header className={styles.header}>
        <Link href="/" className={styles.wordmark}>
          Esplanade
        </Link>
        <nav className={styles.nav} aria-label="Primary">
          <Link href="#how-it-works" className={styles.navLink}>
            How it works
          </Link>
          <Link href={githubUrl} rel="noreferrer" className={styles.navLink}>
            GitHub
          </Link>
          <Link href="#signup" className={styles.signupLink}>
            Get notified
          </Link>
        </nav>
      </header>

      <main>
        <section className={styles.hero} aria-labelledby="hero-title">
          <Stack gap="xl">
            <Text variant="mono" className={styles.eyebrow}>
              Coming soon
            </Text>
            <Stack gap="md">
              <Heading level={1} id="hero-title" className={styles.heroTitle}>
                Your devices, finally in sync.
              </Heading>
              <Text className={styles.lede}>
                Esplanade keeps files, photos, clipboard, and device status in sync across Windows,
                macOS, Linux, Android, and iOS — directly between your devices, encrypted end to
                end.
              </Text>
            </Stack>
            <Stack gap="md" id="signup" className={styles.signup}>
              <SignupForm />
              <Text variant="muted" className={styles.signupNote}>
                No account. No cloud. One email when the first version is ready.
              </Text>
            </Stack>
          </Stack>
        </section>

        <section
          id="how-it-works"
          className={styles.howItWorks}
          aria-labelledby="how-it-works-title"
        >
          <Stack gap="xl">
            <Stack gap="md" className={styles.sectionIntro}>
              <Heading level={2} id="how-it-works-title">
                Continuity without the cloud.
              </Heading>
              <Text>
                Esplanade uses local-first, device-to-device communication. Your files, photos, and
                clipboard content move directly between your devices, encrypted end to end, without
                an intermediary cloud service.
              </Text>
            </Stack>

            <ul className={styles.features}>
              {features.map((feature) => (
                <li key={feature.title}>
                  <Stack gap="sm">
                    <span aria-hidden="true">✓</span>
                    <Heading level={3}>{feature.title}</Heading>
                    <Text variant="muted">{feature.description}</Text>
                  </Stack>
                </li>
              ))}
            </ul>

            <Text variant="mono" className={styles.platforms}>
              Windows · macOS · Linux · Android · iOS
            </Text>
          </Stack>
        </section>
      </main>

      <footer className={styles.footer}>
        <div className={styles.footerContent}>
          <Stack gap="xs">
            <Text>© 2026 Esplanade</Text>
            <Text variant="muted" className={styles.footerMeta}>
              Local-first · End-to-end encrypted
            </Text>
          </Stack>
          <Link href={githubUrl} rel="noreferrer" className={styles.navLink}>
            GitHub
          </Link>
        </div>
      </footer>
    </div>
  );
}
