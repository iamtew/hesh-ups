/* Base theme effects. Optional.
   Rename THEME_ID to the folder name. The plate is theme.css.
   start(panel) runs while the popup is up; stop(panel) runs when it comes down. */
(function (global) {
  var THEME_ID = "base";
  global.SeshThemes = global.SeshThemes || { catalog: [], effects: {} };
  global.SeshThemes.effects[THEME_ID] = {
    start: function () {},
    stop: function () {}
  };
})(window);
