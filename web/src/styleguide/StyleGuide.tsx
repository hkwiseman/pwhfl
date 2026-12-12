import { TablesSection } from './TablesSection'

/**
 * /style-guide: every design piece on one page, with sample data, so the
 * look can be reviewed without real data. Forms and the color and type
 * reference are added in PWH-13.
 */
export function StyleGuide() {
  return (
    <>
      <h1>Style guide</h1>
      <p>
        The building blocks of PWHL Fantasy. All players and numbers here are made up.
      </p>
      <TablesSection />
    </>
  )
}
