const
  EnvironmentKey = 'Environment';
  InstallerKey = 'Software\Juankyyy\Tuick-Tack\Installer';
  OwnedPathValue = 'CommandPath';
  RegString = 1;
  RegExpandString = 2;
  RrfStringTypesNoExpand = $10000006; { RRF_NOEXPAND | RRF_RT_REG_SZ | RRF_RT_REG_EXPAND_SZ }
  ErrorFileNotFound = 2;
  CurrentUserHandle = $80000001;

function QueryRegistryValue(Root: LongWord; SubKey, ValueName: String;
  Flags: LongWord; var ValueType: LongWord; Data: LongWord;
  var DataSize: LongWord): LongInt;
  external 'RegGetValueW@advapi32.dll stdcall';

function ExpandEnvironmentString(Source: String; Destination: String;
  Size: LongWord): LongWord;
  external 'ExpandEnvironmentStringsW@kernel32.dll stdcall';

function ReadUserPath(var UserPath: String; var ValueType: LongWord): Boolean;
var
  Status: LongInt;
  DataSize: LongWord;
begin
  DataSize := 0;
  { Read the type separately so rewrites preserve both the type and raw data. }
  Status := QueryRegistryValue(CurrentUserHandle, EnvironmentKey, 'Path',
    RrfStringTypesNoExpand, ValueType, 0, DataSize);
  if Status = ErrorFileNotFound then
  begin
    UserPath := '';
    ValueType := RegString;
    Result := True;
  end
  else
    Result := (Status = 0) and
      RegQueryStringValue(HKCU, EnvironmentKey, 'Path', UserPath);
end;

function WriteUserPath(const UserPath: String; ValueType: LongWord): Boolean;
begin
  if ValueType = RegExpandString then
    Result := RegWriteExpandStringValue(HKCU, EnvironmentKey, 'Path', UserPath)
  else
    Result := RegWriteStringValue(HKCU, EnvironmentKey, 'Path', UserPath);
end;

function ExpandPathEntry(const Entry: String): String;
var
  Buffer: String;
  Size: LongWord;
begin
  Result := Entry;
  if Pos('%', Entry) = 0 then
    Exit;
  SetLength(Buffer, 32767);
  Size := ExpandEnvironmentString(Entry, Buffer, Length(Buffer));
  if (Size > 0) and (Size <= Length(Buffer)) then
    Result := Copy(Buffer, 1, Size - 1);
end;

function ContainsCommandPath(const UserPath, CommandDir: String;
  ValueType: LongWord): Boolean;
var
  Entries: TArrayOfString;
  Entry: String;
  I: Integer;
begin
  Result := True;
  Entries := StringSplitEx(UserPath, [';'], '"', stAll);
  for I := 0 to GetArrayLength(Entries) - 1 do
  begin
    Entry := RemoveQuotes(Trim(Entries[I]));
    if ValueType = RegExpandString then
      Entry := ExpandPathEntry(Entry);
    if PathSame(RemoveBackslashUnlessRoot(Entry), CommandDir) then
      Exit;
  end;
  Result := False;
end;

function RemoveOwnedCommandPath: Boolean;
var
  OwnedDir, UserPath: String;
  Entries: TArrayOfString;
  ValueType: LongWord;
  I, J: Integer;
begin
  Result := True;
  if not RegQueryStringValue(HKCU, InstallerKey, OwnedPathValue, OwnedDir) then
    Exit;

  Result := False;
  if not ReadUserPath(UserPath, ValueType) then
    Exit;
  Entries := StringSplitEx(UserPath, [';'], '"', stAll);
  { Setup appends its entry. Remove only the last exact match, leaving entries
    that the user added or rewrote in another form alone. }
  for I := GetArrayLength(Entries) - 1 downto 0 do
    if Entries[I] = OwnedDir then
    begin
      for J := I to GetArrayLength(Entries) - 2 do
        Entries[J] := Entries[J + 1];
      SetArrayLength(Entries, GetArrayLength(Entries) - 1);
      if not WriteUserPath(StringJoin(';', Entries), ValueType) then
        Exit;
      Break;
    end;
  Result := RegDeleteValue(HKCU, InstallerKey, OwnedPathValue);
  if Result then
    RegDeleteKeyIfEmpty(HKCU, InstallerKey);
end;

function ConfigureCommandPath(Enabled: Boolean): Boolean;
var
  CommandDir, OwnedDir, UserPath: String;
  ValueType: LongWord;
begin
  if not Enabled then
  begin
    Result := RemoveOwnedCommandPath;
    Exit;
  end;

  Result := False;
  CommandDir := ExpandConstant('{app}\bin');
  if not ReadUserPath(UserPath, ValueType) then
    Exit;
  { A separator or expandable variable in the directory could change the
    meaning of the PATH entry. }
  if (Pos(';', CommandDir) > 0) or
    ((ValueType = RegExpandString) and (Pos('%', CommandDir) > 0)) then
    Exit;

  if RegQueryStringValue(HKCU, InstallerKey, OwnedPathValue, OwnedDir) and
    (OwnedDir <> CommandDir) then
  begin
    if not RemoveOwnedCommandPath then
      Exit;
    if not ReadUserPath(UserPath, ValueType) then
      Exit;
  end;
  if ContainsCommandPath(UserPath, CommandDir, ValueType) then
  begin
    Result := True;
    Exit;
  end;

  if UserPath <> '' then
    UserPath := UserPath + ';';
  if not RegWriteStringValue(HKCU, InstallerKey, OwnedPathValue, CommandDir) then
    Exit;
  Result := WriteUserPath(UserPath + CommandDir, ValueType);
  if not Result then
    if RegDeleteValue(HKCU, InstallerKey, OwnedPathValue) then
      RegDeleteKeyIfEmpty(HKCU, InstallerKey);
end;

procedure ReportPathUpdateFailure;
var
  MessageText: String;
begin
  MessageText := CustomMessage('PathUpdateFailed');
  Log(MessageText);
  SuppressibleMsgBox(MessageText, mbError, MB_OK, IDOK);
end;
