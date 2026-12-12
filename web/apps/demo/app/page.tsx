import {
  Button,
  Card,
  Field,
  Heading,
  Link,
  PasswordInput,
  Select,
  Stack,
  Text,
  TextArea,
  TextInput,
} from "@esplanade/ui";

import styles from "./page.module.css";

export default function Page() {
  return (
    <main className={styles.page}>
      <Stack gap="xl">
        <header className={styles.intro}>
          <Stack gap="md">
            <Text variant="mono">@esplanade/ui</Text>
            <Heading level={1}>A focused UI kit for the web</Heading>
            <Text>
              A compact monochrome component set for landing pages, built on native elements and
              the platform&apos;s own font stack.
            </Text>
            <Text variant="muted">
              Explore the <Link href="#components">components</Link> or see how rendered Markdown
              looks with the <Link href="#prose">prose stylesheet</Link>.
            </Text>
          </Stack>
        </header>

        <section id="components" aria-labelledby="components-title">
          <Stack gap="lg">
            <Heading level={2} id="components-title">
              Components
            </Heading>

            <div className={styles.grid}>
              <Card>
                <Stack gap="md">
                  <Heading level={3}>Button</Heading>
                  <Text variant="muted">Three variants, two sizes, and a monospace option.</Text>
                  <Stack direction="row" gap="sm" className={styles.wrap}>
                    <Button variant="primary">Send files</Button>
                    <Button>Choose destination</Button>
                    <Button variant="ghost">Learn more</Button>
                    <Button size="sm" mono>
                      Small mono
                    </Button>
                    <Button disabled>Unavailable</Button>
                  </Stack>
                </Stack>
              </Card>

              <Card>
                <Stack gap="md">
                  <Heading level={3}>Heading, Text &amp; Link</Heading>
                  <Heading level={4}>Heading four</Heading>
                  <Heading level={5}>Heading five</Heading>
                  <Heading level={6}>Heading six</Heading>
                  <Text>Body copy uses the native font at a comfortable reading size.</Text>
                  <Text variant="muted">Muted text supports secondary information.</Text>
                  <Text variant="mono">Monospace text suits technical values.</Text>
                  <Text>
                    Read the <Link href="#prose">prose typography example</Link>.
                  </Text>
                </Stack>
              </Card>

              <Card>
                <Stack gap="md">
                  <Heading level={3}>Card &amp; Stack</Heading>
                  <Text>
                    Cards group related content. Stacks arrange it vertically or horizontally with
                    consistent gaps.
                  </Text>
                  <Stack direction="row" gap="sm" className={styles.wrap}>
                    <Button size="sm">Horizontal</Button>
                    <Button size="sm" variant="ghost">
                      Wrapping
                    </Button>
                  </Stack>
                  <Stack gap="xs">
                    <Text>Vertical stack</Text>
                    <Text variant="muted">Extra-small spacing</Text>
                  </Stack>
                </Stack>
              </Card>

              <Card className={styles.formCard}>
                <Stack gap="lg">
                  <Stack gap="sm">
                    <Heading level={3}>Form controls</Heading>
                    <Text variant="muted">
                      Fields connect labels, hints, and errors to native form controls.
                    </Text>
                  </Stack>
                  <div className={styles.fields}>
                    <Field label="Device name" hint="Visible to your other devices.">
                      <TextInput
                        type="text"
                        name="device-name"
                        defaultValue="Studio Mac"
                        autoComplete="off"
                      />
                    </Field>
                    <Field label="Recipient email" error="Enter an email address.">
                      <TextInput
                        type="email"
                        name="email"
                        placeholder="name@example.com"
                        autoComplete="email"
                        required
                      />
                    </Field>
                    <Field label="Password" hint="Use at least 12 characters.">
                      <PasswordInput
                        name="password"
                        placeholder="Create a password"
                        autoComplete="new-password"
                        minLength={12}
                        required
                      />
                    </Field>
                    <Field label="Find a device">
                      <TextInput
                        type="search"
                        name="device-search"
                        placeholder="Search by name"
                        autoComplete="off"
                      />
                    </Field>
                    <Field label="Phone number" hint="Include your country code.">
                      <TextInput
                        type="tel"
                        name="phone"
                        placeholder="+1 555 123 4567"
                        autoComplete="tel"
                      />
                    </Field>
                    <Field label="Personal website">
                      <TextInput
                        type="url"
                        name="website"
                        placeholder="https://example.com"
                        autoComplete="url"
                      />
                    </Field>
                    <Field label="Transfer limit" hint="Maximum files per batch.">
                      <TextInput
                        type="number"
                        name="transfer-limit"
                        placeholder="100"
                        min={1}
                        inputMode="numeric"
                      />
                    </Field>
                    <Field label="Available from">
                      <TextInput type="date" name="available-from" />
                    </Field>
                    <Field label="Destination device" hint="Choose where to send your files.">
                      <Select name="destination" placeholder="Choose a device" required>
                        <option value="studio-mac">Studio Mac</option>
                        <option value="living-room-pc">Living room PC</option>
                        <option value="pixel-phone">Pixel phone</option>
                      </Select>
                    </Field>
                    <Field
                      className={styles.full}
                      label="Transfer note"
                      hint="Add context for the recipient (optional)."
                    >
                      <TextArea name="note" placeholder="What are you sending?" />
                    </Field>
                  </div>
                  <Stack direction="row" gap="sm" className={styles.wrap}>
                    <Button variant="primary">Save changes</Button>
                    <Button>Cancel</Button>
                  </Stack>
                </Stack>
              </Card>
            </div>
          </Stack>
        </section>

        <section id="prose" aria-labelledby="prose-title">
          <Stack gap="lg">
            <Stack gap="sm" className={styles.intro}>
              <Heading level={2} id="prose-title">
                Markdown prose
              </Heading>
              <Text variant="muted">
                Import <code>@esplanade/ui/prose.css</code> and add the <code>prose</code> class to
                a rendered Markdown container.
              </Text>
            </Stack>

            <Card>
              <div className="prose">
                <h1>Heading one</h1>
                <h2>Heading two</h2>
                <h3>Heading three</h3>
                <h4>Heading four</h4>
                <h5>Heading five</h5>
                <h6>Heading six</h6>

                <p>
                  Paragraphs use a comfortable measure and rhythm. They can include an{" "}
                  <a href="#components">underlined link</a>, <strong>strong text</strong>,{" "}
                  <b>bold text</b>, <em>emphasized text</em>, and <i>italic text</i>.
                </p>
                <p>
                  Editorial markup includes <del>deleted text</del>, <s>struck text</s>,{" "}
                  <ins>inserted text</ins>, <mark>marked text</mark>, and{" "}
                  <small>small print</small>. Chemical formulas use H<sub>2</sub>O, exponents use
                  x<sup>2</sup>, and <abbr title="HyperText Markup Language">HTML</abbr> can expose
                  an expanded abbreviation.
                </p>
                <p>
                  Inline <code>const device = &quot;Studio Mac&quot;;</code> stays compact, while{" "}
                  <kbd>⌘</kbd> <kbd>K</kbd> marks keyboard input.
                  <br />
                  A forced line break starts this line without opening another paragraph.
                </p>

                <ul>
                  <li>
                    An unordered item
                    <ul>
                      <li>A nested unordered item</li>
                    </ul>
                  </li>
                  <li>
                    <input type="checkbox" defaultChecked disabled aria-label="Completed task" />{" "}
                    A completed task
                  </li>
                  <li>
                    <input type="checkbox" disabled aria-label="Remaining task" /> A remaining task
                  </li>
                </ul>

                <ol>
                  <li>
                    The first ordered item
                    <ol>
                      <li>A nested ordered item</li>
                    </ol>
                  </li>
                  <li>The second ordered item</li>
                </ol>

                <blockquote>
                  <p>
                    Blockquotes use muted text and a subtle border for quotations or supporting
                    context.
                  </p>
                </blockquote>

                <pre>
                  <code>{`import { Button } from "@esplanade/ui";

export const sendButton = <Button variant="primary">Send</Button>;`}</code>
                </pre>

                <hr />

                <figure>
                  <img src="/prose-image.svg" alt="Abstract monochrome mountains" />
                  <figcaption>Images and captions share the prose rhythm.</figcaption>
                </figure>

                <details>
                  <summary>Additional details</summary>
                  <p>Disclosure content remains readable and uses the same spacing tokens.</p>
                </details>

                <dl>
                  <dt>Local-first</dt>
                  <dd>Devices communicate directly whenever possible.</dd>
                  <dt>Native</dt>
                  <dd>Platform elements and fonts provide familiar behavior.</dd>
                </dl>
              </div>
            </Card>
          </Stack>
        </section>
      </Stack>
    </main>
  );
}
