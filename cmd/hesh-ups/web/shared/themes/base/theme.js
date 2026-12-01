/* Optional. Delete this file if the theme is CSS only.
   THEME_ID must match the folder name and data-theme in theme.css.
   The app calls start(panel) when the popup is shown and stop(panel) when it is hidden.
   panel is the .theme-panel element. One argument. Keep stop able to undo start. */
(function (global) {
  var THEME_ID = "base";
  global.SeshThemes = global.SeshThemes || { catalog: [], effects: {} };
  global.SeshThemes.effects[THEME_ID] = {
    start: function (panel) {},
    stop: function (panel) {}
  };
})(window);
