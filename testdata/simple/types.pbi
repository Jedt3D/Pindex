; Type definitions

#MAX_NAME_LEN = 256

Structure ItemInfo
  Name.s
  Type.i
  Size.q
  Modified.i
EndStructure

Structure AppConfig
  Title.s
  Version.s
  MaxItems.i
  Debug.i
EndStructure

Interface IProcessor
  Process(*item.ItemInfo)
  GetStatus.i()
EndInterface
