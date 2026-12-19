/* Optional. Delete this file if the wash is CSS only.
   WASH_ID must match the folder name and data-wash in wash.css.
   The app calls start(panel) when the popup is shown and stop(panel) when it is hidden.
   panel is the .wash-panel element. One argument. Keep stop able to undo start. */
(function (global) {
  var WASH_ID = "drift";
  global.SeshWashes = global.SeshWashes || { effects: {} };
  global.SeshWashes.effects[WASH_ID] = {
    start: function (panel) {},
    stop: function (panel) {}
  };
})(window);
