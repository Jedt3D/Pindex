; Simple PureBasic test project
; Main source file

XIncludeFile "types.pbi"
XIncludeFile "utils.pbi"

#APP_VERSION = "1.0.0"
#MAX_ITEMS = 100

Global g_AppRunning.i = #True
Global g_ItemCount.i

Enumeration
  #ITEM_NONE
  #ITEM_FILE
  #ITEM_FOLDER
EndEnumeration

Procedure.i Main()
  OpenConsole()
  PrintN("Hello from pindex test!")

  Define item.ItemInfo
  item\Name = "test"
  item\Type = #ITEM_FILE

  result.i = ProcessItem(@item)
  PrintN("Result: " + Str(result))

  CloseConsole()
  ProcedureReturn 0
EndProcedure

Main()
