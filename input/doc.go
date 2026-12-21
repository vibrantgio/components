// A field takes its own measured height from the density rather than the
// control height: the platform draws a field taller than the button standing
// beside it. The height is measured per control and per variant: a text field,
// a search field on the content and a search field in a sidebar each have a
// height of their own, and a field in a toolbar takes the toolbar control's
// height.
//
// A bordered text field that is not a search field has the edge wherever it
// stands. A bordered text field sets its text in the System font role.
//
// The text field is uncontrolled. Props.Seed pre-fills a newly created
// instance so an existing value can be edited rather than retyped, but a later
// Seed does not touch a live instance — rebuild the field, keyed on an epoch,
// to reseed it. TextField draws text in the theme's SystemFont role, shaped
// with the theme's shaper (Typography.Shaper()); Props.Shaper is an explicit
// per-instance override for the rare case where one control must shape with a
// different shaper than the theme provides.
package input
