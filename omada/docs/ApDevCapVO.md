# ApDevCapVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DefaultRssiLed** | Pointer to **[]int32** |  | [optional] 
**EirpStatus** | Pointer to **int32** |  | [optional] 
**MeshChainNum** | Pointer to **int32** |  | [optional] 
**NeedFullSync** | Pointer to **bool** |  | [optional] 
**NotSupportLanClient** | Pointer to **bool** |  | [optional] 
**P2pRoleDefault** | Pointer to **int32** |  | [optional] 
**PowerSavingMode** | Pointer to **[]int32** |  | [optional] 
**RssiLedIds** | Pointer to **[]string** |  | [optional] 
**RssiLedNum** | Pointer to **int32** |  | [optional] 
**Support6GPpsk** | Pointer to **bool** |  | [optional] 
**SupportAfc** | Pointer to **bool** |  | [optional] 
**SupportAiQos** | Pointer to **bool** |  | [optional] 
**SupportAntSwitch** | Pointer to **bool** |  | [optional] 
**SupportAnteGainSetting2g** | Pointer to **bool** |  | [optional] 
**SupportAnteGainSetting5g** | Pointer to **bool** |  | [optional] 
**SupportAnteGainSetting5g2** | Pointer to **bool** |  | [optional] 
**SupportAnteGainSetting6g** | Pointer to **bool** |  | [optional] 
**SupportAntennaDirection** | Pointer to **[]int32** |  | [optional] 
**SupportCapture** | Pointer to **bool** |  | [optional] 
**SupportClientNum** | Pointer to **int32** |  | [optional] 
**SupportConfigSync** | Pointer to **bool** |  | [optional] 
**SupportDisableHwReset** | Pointer to **bool** |  | [optional] 
**SupportEnableSlideSwitch** | Pointer to **bool** |  | [optional] 
**SupportEnergySaving** | Pointer to **bool** |  | [optional] 
**SupportGPON** | Pointer to **bool** |  | [optional] 
**SupportGps** | Pointer to **bool** |  | [optional] 
**SupportIpv6** | Pointer to **bool** |  | [optional] 
**SupportL3Access** | Pointer to **bool** |  | [optional] 
**SupportLag** | Pointer to **bool** |  | [optional] 
**SupportLagAlg** | Pointer to [**[]APLagModeVO**](APLagModeVO.md) |  | [optional] 
**SupportLanMCastStat** | Pointer to **bool** |  | [optional] 
**SupportLed** | Pointer to **bool** |  | [optional] 
**SupportLldp** | Pointer to **bool** |  | [optional] 
**SupportLoadBalance** | Pointer to **bool** |  | [optional] 
**SupportLoopbackDetect** | Pointer to **bool** |  | [optional] 
**SupportManageRateControl** | Pointer to **bool** |  | [optional] 
**SupportMaxAssocClient2g** | Pointer to **int32** |  | [optional] 
**SupportMaxAssocClient5g** | Pointer to **int32** |  | [optional] 
**SupportMaxAssocClient5g2** | Pointer to **int32** |  | [optional] 
**SupportMaxAssocClient6g** | Pointer to **int32** |  | [optional] 
**SupportMeshPriority** | Pointer to **bool** |  | [optional] 
**SupportMgtSsid2g** | Pointer to **int32** |  | [optional] 
**SupportMgtSsid5g** | Pointer to **int32** |  | [optional] 
**SupportMgtSsid5g2** | Pointer to **int32** |  | [optional] 
**SupportMgtSsid6g** | Pointer to **int32** |  | [optional] 
**SupportMloMesh** | Pointer to **int32** |  | [optional] 
**SupportOFDMA2g** | Pointer to **bool** |  | [optional] 
**SupportOFDMA5g** | Pointer to **bool** |  | [optional] 
**SupportOFDMA5g2** | Pointer to **bool** |  | [optional] 
**SupportOFDMA6g** | Pointer to **bool** |  | [optional] 
**SupportOTACapture** | Pointer to **bool** |  | [optional] 
**SupportP2pRoleEdit** | Pointer to **bool** |  | [optional] 
**SupportPa** | Pointer to **int32** |  | [optional] 
**SupportPoeInputStatus** | Pointer to **bool** |  | [optional] 
**SupportPoeOutIndependent** | Pointer to **bool** |  | [optional] 
**SupportPortStatus** | Pointer to **bool** |  | [optional] 
**SupportQos** | Pointer to **bool** |  | [optional] 
**SupportRFscan2g** | Pointer to **bool** |  | [optional] 
**SupportRFscan5g** | Pointer to **bool** |  | [optional] 
**SupportRFscan5g2** | Pointer to **bool** |  | [optional] 
**SupportRFscan6g** | Pointer to **bool** |  | [optional] 
**SupportRadioMode2g** | Pointer to **int32** |  | [optional] 
**SupportRadioMode5g** | Pointer to **int32** |  | [optional] 
**SupportRadioMode6g** | Pointer to **int32** |  | [optional] 
**SupportReportEffectSsid** | Pointer to **bool** |  | [optional] 
**SupportRssi** | Pointer to **bool** |  | [optional] 
**SupportRunningConfig** | Pointer to **bool** |  | [optional] 
**SupportScanRadio** | Pointer to **bool** |  | [optional] 
**SupportSingleBandRFScan** | Pointer to **bool** |  | [optional] 
**SupportSpeedTest** | Pointer to **bool** |  | [optional] 
**SupportStreamCapture** | Pointer to **bool** |  | [optional] 
**SupportTrunkSetting** | Pointer to **bool** |  | [optional] 
**SupportUplink** | Pointer to **bool** |  | [optional] 
**SupportVoip** | Pointer to **bool** |  | [optional] 
**SupportVoipVlanSetting** | Pointer to **bool** |  | [optional] 
**SupportWifiControl** | Pointer to **bool** |  | [optional] 
**SupportWirelessAdvanced** | Pointer to **bool** |  | [optional] 
**VoipPorts** | Pointer to **[]string** |  | [optional] 

## Methods

### NewApDevCapVO

`func NewApDevCapVO() *ApDevCapVO`

NewApDevCapVO instantiates a new ApDevCapVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApDevCapVOWithDefaults

`func NewApDevCapVOWithDefaults() *ApDevCapVO`

NewApDevCapVOWithDefaults instantiates a new ApDevCapVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDefaultRssiLed

`func (o *ApDevCapVO) GetDefaultRssiLed() []int32`

GetDefaultRssiLed returns the DefaultRssiLed field if non-nil, zero value otherwise.

### GetDefaultRssiLedOk

`func (o *ApDevCapVO) GetDefaultRssiLedOk() (*[]int32, bool)`

GetDefaultRssiLedOk returns a tuple with the DefaultRssiLed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefaultRssiLed

`func (o *ApDevCapVO) SetDefaultRssiLed(v []int32)`

SetDefaultRssiLed sets DefaultRssiLed field to given value.

### HasDefaultRssiLed

`func (o *ApDevCapVO) HasDefaultRssiLed() bool`

HasDefaultRssiLed returns a boolean if a field has been set.

### GetEirpStatus

`func (o *ApDevCapVO) GetEirpStatus() int32`

GetEirpStatus returns the EirpStatus field if non-nil, zero value otherwise.

### GetEirpStatusOk

`func (o *ApDevCapVO) GetEirpStatusOk() (*int32, bool)`

GetEirpStatusOk returns a tuple with the EirpStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEirpStatus

`func (o *ApDevCapVO) SetEirpStatus(v int32)`

SetEirpStatus sets EirpStatus field to given value.

### HasEirpStatus

`func (o *ApDevCapVO) HasEirpStatus() bool`

HasEirpStatus returns a boolean if a field has been set.

### GetMeshChainNum

`func (o *ApDevCapVO) GetMeshChainNum() int32`

GetMeshChainNum returns the MeshChainNum field if non-nil, zero value otherwise.

### GetMeshChainNumOk

`func (o *ApDevCapVO) GetMeshChainNumOk() (*int32, bool)`

GetMeshChainNumOk returns a tuple with the MeshChainNum field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeshChainNum

`func (o *ApDevCapVO) SetMeshChainNum(v int32)`

SetMeshChainNum sets MeshChainNum field to given value.

### HasMeshChainNum

`func (o *ApDevCapVO) HasMeshChainNum() bool`

HasMeshChainNum returns a boolean if a field has been set.

### GetNeedFullSync

`func (o *ApDevCapVO) GetNeedFullSync() bool`

GetNeedFullSync returns the NeedFullSync field if non-nil, zero value otherwise.

### GetNeedFullSyncOk

`func (o *ApDevCapVO) GetNeedFullSyncOk() (*bool, bool)`

GetNeedFullSyncOk returns a tuple with the NeedFullSync field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNeedFullSync

`func (o *ApDevCapVO) SetNeedFullSync(v bool)`

SetNeedFullSync sets NeedFullSync field to given value.

### HasNeedFullSync

`func (o *ApDevCapVO) HasNeedFullSync() bool`

HasNeedFullSync returns a boolean if a field has been set.

### GetNotSupportLanClient

`func (o *ApDevCapVO) GetNotSupportLanClient() bool`

GetNotSupportLanClient returns the NotSupportLanClient field if non-nil, zero value otherwise.

### GetNotSupportLanClientOk

`func (o *ApDevCapVO) GetNotSupportLanClientOk() (*bool, bool)`

GetNotSupportLanClientOk returns a tuple with the NotSupportLanClient field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNotSupportLanClient

`func (o *ApDevCapVO) SetNotSupportLanClient(v bool)`

SetNotSupportLanClient sets NotSupportLanClient field to given value.

### HasNotSupportLanClient

`func (o *ApDevCapVO) HasNotSupportLanClient() bool`

HasNotSupportLanClient returns a boolean if a field has been set.

### GetP2pRoleDefault

`func (o *ApDevCapVO) GetP2pRoleDefault() int32`

GetP2pRoleDefault returns the P2pRoleDefault field if non-nil, zero value otherwise.

### GetP2pRoleDefaultOk

`func (o *ApDevCapVO) GetP2pRoleDefaultOk() (*int32, bool)`

GetP2pRoleDefaultOk returns a tuple with the P2pRoleDefault field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetP2pRoleDefault

`func (o *ApDevCapVO) SetP2pRoleDefault(v int32)`

SetP2pRoleDefault sets P2pRoleDefault field to given value.

### HasP2pRoleDefault

`func (o *ApDevCapVO) HasP2pRoleDefault() bool`

HasP2pRoleDefault returns a boolean if a field has been set.

### GetPowerSavingMode

`func (o *ApDevCapVO) GetPowerSavingMode() []int32`

GetPowerSavingMode returns the PowerSavingMode field if non-nil, zero value otherwise.

### GetPowerSavingModeOk

`func (o *ApDevCapVO) GetPowerSavingModeOk() (*[]int32, bool)`

GetPowerSavingModeOk returns a tuple with the PowerSavingMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPowerSavingMode

`func (o *ApDevCapVO) SetPowerSavingMode(v []int32)`

SetPowerSavingMode sets PowerSavingMode field to given value.

### HasPowerSavingMode

`func (o *ApDevCapVO) HasPowerSavingMode() bool`

HasPowerSavingMode returns a boolean if a field has been set.

### GetRssiLedIds

`func (o *ApDevCapVO) GetRssiLedIds() []string`

GetRssiLedIds returns the RssiLedIds field if non-nil, zero value otherwise.

### GetRssiLedIdsOk

`func (o *ApDevCapVO) GetRssiLedIdsOk() (*[]string, bool)`

GetRssiLedIdsOk returns a tuple with the RssiLedIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRssiLedIds

`func (o *ApDevCapVO) SetRssiLedIds(v []string)`

SetRssiLedIds sets RssiLedIds field to given value.

### HasRssiLedIds

`func (o *ApDevCapVO) HasRssiLedIds() bool`

HasRssiLedIds returns a boolean if a field has been set.

### GetRssiLedNum

`func (o *ApDevCapVO) GetRssiLedNum() int32`

GetRssiLedNum returns the RssiLedNum field if non-nil, zero value otherwise.

### GetRssiLedNumOk

`func (o *ApDevCapVO) GetRssiLedNumOk() (*int32, bool)`

GetRssiLedNumOk returns a tuple with the RssiLedNum field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRssiLedNum

`func (o *ApDevCapVO) SetRssiLedNum(v int32)`

SetRssiLedNum sets RssiLedNum field to given value.

### HasRssiLedNum

`func (o *ApDevCapVO) HasRssiLedNum() bool`

HasRssiLedNum returns a boolean if a field has been set.

### GetSupport6GPpsk

`func (o *ApDevCapVO) GetSupport6GPpsk() bool`

GetSupport6GPpsk returns the Support6GPpsk field if non-nil, zero value otherwise.

### GetSupport6GPpskOk

`func (o *ApDevCapVO) GetSupport6GPpskOk() (*bool, bool)`

GetSupport6GPpskOk returns a tuple with the Support6GPpsk field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupport6GPpsk

`func (o *ApDevCapVO) SetSupport6GPpsk(v bool)`

SetSupport6GPpsk sets Support6GPpsk field to given value.

### HasSupport6GPpsk

`func (o *ApDevCapVO) HasSupport6GPpsk() bool`

HasSupport6GPpsk returns a boolean if a field has been set.

### GetSupportAfc

`func (o *ApDevCapVO) GetSupportAfc() bool`

GetSupportAfc returns the SupportAfc field if non-nil, zero value otherwise.

### GetSupportAfcOk

`func (o *ApDevCapVO) GetSupportAfcOk() (*bool, bool)`

GetSupportAfcOk returns a tuple with the SupportAfc field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportAfc

`func (o *ApDevCapVO) SetSupportAfc(v bool)`

SetSupportAfc sets SupportAfc field to given value.

### HasSupportAfc

`func (o *ApDevCapVO) HasSupportAfc() bool`

HasSupportAfc returns a boolean if a field has been set.

### GetSupportAiQos

`func (o *ApDevCapVO) GetSupportAiQos() bool`

GetSupportAiQos returns the SupportAiQos field if non-nil, zero value otherwise.

### GetSupportAiQosOk

`func (o *ApDevCapVO) GetSupportAiQosOk() (*bool, bool)`

GetSupportAiQosOk returns a tuple with the SupportAiQos field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportAiQos

`func (o *ApDevCapVO) SetSupportAiQos(v bool)`

SetSupportAiQos sets SupportAiQos field to given value.

### HasSupportAiQos

`func (o *ApDevCapVO) HasSupportAiQos() bool`

HasSupportAiQos returns a boolean if a field has been set.

### GetSupportAntSwitch

`func (o *ApDevCapVO) GetSupportAntSwitch() bool`

GetSupportAntSwitch returns the SupportAntSwitch field if non-nil, zero value otherwise.

### GetSupportAntSwitchOk

`func (o *ApDevCapVO) GetSupportAntSwitchOk() (*bool, bool)`

GetSupportAntSwitchOk returns a tuple with the SupportAntSwitch field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportAntSwitch

`func (o *ApDevCapVO) SetSupportAntSwitch(v bool)`

SetSupportAntSwitch sets SupportAntSwitch field to given value.

### HasSupportAntSwitch

`func (o *ApDevCapVO) HasSupportAntSwitch() bool`

HasSupportAntSwitch returns a boolean if a field has been set.

### GetSupportAnteGainSetting2g

`func (o *ApDevCapVO) GetSupportAnteGainSetting2g() bool`

GetSupportAnteGainSetting2g returns the SupportAnteGainSetting2g field if non-nil, zero value otherwise.

### GetSupportAnteGainSetting2gOk

`func (o *ApDevCapVO) GetSupportAnteGainSetting2gOk() (*bool, bool)`

GetSupportAnteGainSetting2gOk returns a tuple with the SupportAnteGainSetting2g field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportAnteGainSetting2g

`func (o *ApDevCapVO) SetSupportAnteGainSetting2g(v bool)`

SetSupportAnteGainSetting2g sets SupportAnteGainSetting2g field to given value.

### HasSupportAnteGainSetting2g

`func (o *ApDevCapVO) HasSupportAnteGainSetting2g() bool`

HasSupportAnteGainSetting2g returns a boolean if a field has been set.

### GetSupportAnteGainSetting5g

`func (o *ApDevCapVO) GetSupportAnteGainSetting5g() bool`

GetSupportAnteGainSetting5g returns the SupportAnteGainSetting5g field if non-nil, zero value otherwise.

### GetSupportAnteGainSetting5gOk

`func (o *ApDevCapVO) GetSupportAnteGainSetting5gOk() (*bool, bool)`

GetSupportAnteGainSetting5gOk returns a tuple with the SupportAnteGainSetting5g field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportAnteGainSetting5g

`func (o *ApDevCapVO) SetSupportAnteGainSetting5g(v bool)`

SetSupportAnteGainSetting5g sets SupportAnteGainSetting5g field to given value.

### HasSupportAnteGainSetting5g

`func (o *ApDevCapVO) HasSupportAnteGainSetting5g() bool`

HasSupportAnteGainSetting5g returns a boolean if a field has been set.

### GetSupportAnteGainSetting5g2

`func (o *ApDevCapVO) GetSupportAnteGainSetting5g2() bool`

GetSupportAnteGainSetting5g2 returns the SupportAnteGainSetting5g2 field if non-nil, zero value otherwise.

### GetSupportAnteGainSetting5g2Ok

`func (o *ApDevCapVO) GetSupportAnteGainSetting5g2Ok() (*bool, bool)`

GetSupportAnteGainSetting5g2Ok returns a tuple with the SupportAnteGainSetting5g2 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportAnteGainSetting5g2

`func (o *ApDevCapVO) SetSupportAnteGainSetting5g2(v bool)`

SetSupportAnteGainSetting5g2 sets SupportAnteGainSetting5g2 field to given value.

### HasSupportAnteGainSetting5g2

`func (o *ApDevCapVO) HasSupportAnteGainSetting5g2() bool`

HasSupportAnteGainSetting5g2 returns a boolean if a field has been set.

### GetSupportAnteGainSetting6g

`func (o *ApDevCapVO) GetSupportAnteGainSetting6g() bool`

GetSupportAnteGainSetting6g returns the SupportAnteGainSetting6g field if non-nil, zero value otherwise.

### GetSupportAnteGainSetting6gOk

`func (o *ApDevCapVO) GetSupportAnteGainSetting6gOk() (*bool, bool)`

GetSupportAnteGainSetting6gOk returns a tuple with the SupportAnteGainSetting6g field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportAnteGainSetting6g

`func (o *ApDevCapVO) SetSupportAnteGainSetting6g(v bool)`

SetSupportAnteGainSetting6g sets SupportAnteGainSetting6g field to given value.

### HasSupportAnteGainSetting6g

`func (o *ApDevCapVO) HasSupportAnteGainSetting6g() bool`

HasSupportAnteGainSetting6g returns a boolean if a field has been set.

### GetSupportAntennaDirection

`func (o *ApDevCapVO) GetSupportAntennaDirection() []int32`

GetSupportAntennaDirection returns the SupportAntennaDirection field if non-nil, zero value otherwise.

### GetSupportAntennaDirectionOk

`func (o *ApDevCapVO) GetSupportAntennaDirectionOk() (*[]int32, bool)`

GetSupportAntennaDirectionOk returns a tuple with the SupportAntennaDirection field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportAntennaDirection

`func (o *ApDevCapVO) SetSupportAntennaDirection(v []int32)`

SetSupportAntennaDirection sets SupportAntennaDirection field to given value.

### HasSupportAntennaDirection

`func (o *ApDevCapVO) HasSupportAntennaDirection() bool`

HasSupportAntennaDirection returns a boolean if a field has been set.

### GetSupportCapture

`func (o *ApDevCapVO) GetSupportCapture() bool`

GetSupportCapture returns the SupportCapture field if non-nil, zero value otherwise.

### GetSupportCaptureOk

`func (o *ApDevCapVO) GetSupportCaptureOk() (*bool, bool)`

GetSupportCaptureOk returns a tuple with the SupportCapture field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportCapture

`func (o *ApDevCapVO) SetSupportCapture(v bool)`

SetSupportCapture sets SupportCapture field to given value.

### HasSupportCapture

`func (o *ApDevCapVO) HasSupportCapture() bool`

HasSupportCapture returns a boolean if a field has been set.

### GetSupportClientNum

`func (o *ApDevCapVO) GetSupportClientNum() int32`

GetSupportClientNum returns the SupportClientNum field if non-nil, zero value otherwise.

### GetSupportClientNumOk

`func (o *ApDevCapVO) GetSupportClientNumOk() (*int32, bool)`

GetSupportClientNumOk returns a tuple with the SupportClientNum field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportClientNum

`func (o *ApDevCapVO) SetSupportClientNum(v int32)`

SetSupportClientNum sets SupportClientNum field to given value.

### HasSupportClientNum

`func (o *ApDevCapVO) HasSupportClientNum() bool`

HasSupportClientNum returns a boolean if a field has been set.

### GetSupportConfigSync

`func (o *ApDevCapVO) GetSupportConfigSync() bool`

GetSupportConfigSync returns the SupportConfigSync field if non-nil, zero value otherwise.

### GetSupportConfigSyncOk

`func (o *ApDevCapVO) GetSupportConfigSyncOk() (*bool, bool)`

GetSupportConfigSyncOk returns a tuple with the SupportConfigSync field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportConfigSync

`func (o *ApDevCapVO) SetSupportConfigSync(v bool)`

SetSupportConfigSync sets SupportConfigSync field to given value.

### HasSupportConfigSync

`func (o *ApDevCapVO) HasSupportConfigSync() bool`

HasSupportConfigSync returns a boolean if a field has been set.

### GetSupportDisableHwReset

`func (o *ApDevCapVO) GetSupportDisableHwReset() bool`

GetSupportDisableHwReset returns the SupportDisableHwReset field if non-nil, zero value otherwise.

### GetSupportDisableHwResetOk

`func (o *ApDevCapVO) GetSupportDisableHwResetOk() (*bool, bool)`

GetSupportDisableHwResetOk returns a tuple with the SupportDisableHwReset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportDisableHwReset

`func (o *ApDevCapVO) SetSupportDisableHwReset(v bool)`

SetSupportDisableHwReset sets SupportDisableHwReset field to given value.

### HasSupportDisableHwReset

`func (o *ApDevCapVO) HasSupportDisableHwReset() bool`

HasSupportDisableHwReset returns a boolean if a field has been set.

### GetSupportEnableSlideSwitch

`func (o *ApDevCapVO) GetSupportEnableSlideSwitch() bool`

GetSupportEnableSlideSwitch returns the SupportEnableSlideSwitch field if non-nil, zero value otherwise.

### GetSupportEnableSlideSwitchOk

`func (o *ApDevCapVO) GetSupportEnableSlideSwitchOk() (*bool, bool)`

GetSupportEnableSlideSwitchOk returns a tuple with the SupportEnableSlideSwitch field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportEnableSlideSwitch

`func (o *ApDevCapVO) SetSupportEnableSlideSwitch(v bool)`

SetSupportEnableSlideSwitch sets SupportEnableSlideSwitch field to given value.

### HasSupportEnableSlideSwitch

`func (o *ApDevCapVO) HasSupportEnableSlideSwitch() bool`

HasSupportEnableSlideSwitch returns a boolean if a field has been set.

### GetSupportEnergySaving

`func (o *ApDevCapVO) GetSupportEnergySaving() bool`

GetSupportEnergySaving returns the SupportEnergySaving field if non-nil, zero value otherwise.

### GetSupportEnergySavingOk

`func (o *ApDevCapVO) GetSupportEnergySavingOk() (*bool, bool)`

GetSupportEnergySavingOk returns a tuple with the SupportEnergySaving field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportEnergySaving

`func (o *ApDevCapVO) SetSupportEnergySaving(v bool)`

SetSupportEnergySaving sets SupportEnergySaving field to given value.

### HasSupportEnergySaving

`func (o *ApDevCapVO) HasSupportEnergySaving() bool`

HasSupportEnergySaving returns a boolean if a field has been set.

### GetSupportGPON

`func (o *ApDevCapVO) GetSupportGPON() bool`

GetSupportGPON returns the SupportGPON field if non-nil, zero value otherwise.

### GetSupportGPONOk

`func (o *ApDevCapVO) GetSupportGPONOk() (*bool, bool)`

GetSupportGPONOk returns a tuple with the SupportGPON field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportGPON

`func (o *ApDevCapVO) SetSupportGPON(v bool)`

SetSupportGPON sets SupportGPON field to given value.

### HasSupportGPON

`func (o *ApDevCapVO) HasSupportGPON() bool`

HasSupportGPON returns a boolean if a field has been set.

### GetSupportGps

`func (o *ApDevCapVO) GetSupportGps() bool`

GetSupportGps returns the SupportGps field if non-nil, zero value otherwise.

### GetSupportGpsOk

`func (o *ApDevCapVO) GetSupportGpsOk() (*bool, bool)`

GetSupportGpsOk returns a tuple with the SupportGps field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportGps

`func (o *ApDevCapVO) SetSupportGps(v bool)`

SetSupportGps sets SupportGps field to given value.

### HasSupportGps

`func (o *ApDevCapVO) HasSupportGps() bool`

HasSupportGps returns a boolean if a field has been set.

### GetSupportIpv6

`func (o *ApDevCapVO) GetSupportIpv6() bool`

GetSupportIpv6 returns the SupportIpv6 field if non-nil, zero value otherwise.

### GetSupportIpv6Ok

`func (o *ApDevCapVO) GetSupportIpv6Ok() (*bool, bool)`

GetSupportIpv6Ok returns a tuple with the SupportIpv6 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportIpv6

`func (o *ApDevCapVO) SetSupportIpv6(v bool)`

SetSupportIpv6 sets SupportIpv6 field to given value.

### HasSupportIpv6

`func (o *ApDevCapVO) HasSupportIpv6() bool`

HasSupportIpv6 returns a boolean if a field has been set.

### GetSupportL3Access

`func (o *ApDevCapVO) GetSupportL3Access() bool`

GetSupportL3Access returns the SupportL3Access field if non-nil, zero value otherwise.

### GetSupportL3AccessOk

`func (o *ApDevCapVO) GetSupportL3AccessOk() (*bool, bool)`

GetSupportL3AccessOk returns a tuple with the SupportL3Access field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportL3Access

`func (o *ApDevCapVO) SetSupportL3Access(v bool)`

SetSupportL3Access sets SupportL3Access field to given value.

### HasSupportL3Access

`func (o *ApDevCapVO) HasSupportL3Access() bool`

HasSupportL3Access returns a boolean if a field has been set.

### GetSupportLag

`func (o *ApDevCapVO) GetSupportLag() bool`

GetSupportLag returns the SupportLag field if non-nil, zero value otherwise.

### GetSupportLagOk

`func (o *ApDevCapVO) GetSupportLagOk() (*bool, bool)`

GetSupportLagOk returns a tuple with the SupportLag field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportLag

`func (o *ApDevCapVO) SetSupportLag(v bool)`

SetSupportLag sets SupportLag field to given value.

### HasSupportLag

`func (o *ApDevCapVO) HasSupportLag() bool`

HasSupportLag returns a boolean if a field has been set.

### GetSupportLagAlg

`func (o *ApDevCapVO) GetSupportLagAlg() []APLagModeVO`

GetSupportLagAlg returns the SupportLagAlg field if non-nil, zero value otherwise.

### GetSupportLagAlgOk

`func (o *ApDevCapVO) GetSupportLagAlgOk() (*[]APLagModeVO, bool)`

GetSupportLagAlgOk returns a tuple with the SupportLagAlg field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportLagAlg

`func (o *ApDevCapVO) SetSupportLagAlg(v []APLagModeVO)`

SetSupportLagAlg sets SupportLagAlg field to given value.

### HasSupportLagAlg

`func (o *ApDevCapVO) HasSupportLagAlg() bool`

HasSupportLagAlg returns a boolean if a field has been set.

### GetSupportLanMCastStat

`func (o *ApDevCapVO) GetSupportLanMCastStat() bool`

GetSupportLanMCastStat returns the SupportLanMCastStat field if non-nil, zero value otherwise.

### GetSupportLanMCastStatOk

`func (o *ApDevCapVO) GetSupportLanMCastStatOk() (*bool, bool)`

GetSupportLanMCastStatOk returns a tuple with the SupportLanMCastStat field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportLanMCastStat

`func (o *ApDevCapVO) SetSupportLanMCastStat(v bool)`

SetSupportLanMCastStat sets SupportLanMCastStat field to given value.

### HasSupportLanMCastStat

`func (o *ApDevCapVO) HasSupportLanMCastStat() bool`

HasSupportLanMCastStat returns a boolean if a field has been set.

### GetSupportLed

`func (o *ApDevCapVO) GetSupportLed() bool`

GetSupportLed returns the SupportLed field if non-nil, zero value otherwise.

### GetSupportLedOk

`func (o *ApDevCapVO) GetSupportLedOk() (*bool, bool)`

GetSupportLedOk returns a tuple with the SupportLed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportLed

`func (o *ApDevCapVO) SetSupportLed(v bool)`

SetSupportLed sets SupportLed field to given value.

### HasSupportLed

`func (o *ApDevCapVO) HasSupportLed() bool`

HasSupportLed returns a boolean if a field has been set.

### GetSupportLldp

`func (o *ApDevCapVO) GetSupportLldp() bool`

GetSupportLldp returns the SupportLldp field if non-nil, zero value otherwise.

### GetSupportLldpOk

`func (o *ApDevCapVO) GetSupportLldpOk() (*bool, bool)`

GetSupportLldpOk returns a tuple with the SupportLldp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportLldp

`func (o *ApDevCapVO) SetSupportLldp(v bool)`

SetSupportLldp sets SupportLldp field to given value.

### HasSupportLldp

`func (o *ApDevCapVO) HasSupportLldp() bool`

HasSupportLldp returns a boolean if a field has been set.

### GetSupportLoadBalance

`func (o *ApDevCapVO) GetSupportLoadBalance() bool`

GetSupportLoadBalance returns the SupportLoadBalance field if non-nil, zero value otherwise.

### GetSupportLoadBalanceOk

`func (o *ApDevCapVO) GetSupportLoadBalanceOk() (*bool, bool)`

GetSupportLoadBalanceOk returns a tuple with the SupportLoadBalance field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportLoadBalance

`func (o *ApDevCapVO) SetSupportLoadBalance(v bool)`

SetSupportLoadBalance sets SupportLoadBalance field to given value.

### HasSupportLoadBalance

`func (o *ApDevCapVO) HasSupportLoadBalance() bool`

HasSupportLoadBalance returns a boolean if a field has been set.

### GetSupportLoopbackDetect

`func (o *ApDevCapVO) GetSupportLoopbackDetect() bool`

GetSupportLoopbackDetect returns the SupportLoopbackDetect field if non-nil, zero value otherwise.

### GetSupportLoopbackDetectOk

`func (o *ApDevCapVO) GetSupportLoopbackDetectOk() (*bool, bool)`

GetSupportLoopbackDetectOk returns a tuple with the SupportLoopbackDetect field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportLoopbackDetect

`func (o *ApDevCapVO) SetSupportLoopbackDetect(v bool)`

SetSupportLoopbackDetect sets SupportLoopbackDetect field to given value.

### HasSupportLoopbackDetect

`func (o *ApDevCapVO) HasSupportLoopbackDetect() bool`

HasSupportLoopbackDetect returns a boolean if a field has been set.

### GetSupportManageRateControl

`func (o *ApDevCapVO) GetSupportManageRateControl() bool`

GetSupportManageRateControl returns the SupportManageRateControl field if non-nil, zero value otherwise.

### GetSupportManageRateControlOk

`func (o *ApDevCapVO) GetSupportManageRateControlOk() (*bool, bool)`

GetSupportManageRateControlOk returns a tuple with the SupportManageRateControl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportManageRateControl

`func (o *ApDevCapVO) SetSupportManageRateControl(v bool)`

SetSupportManageRateControl sets SupportManageRateControl field to given value.

### HasSupportManageRateControl

`func (o *ApDevCapVO) HasSupportManageRateControl() bool`

HasSupportManageRateControl returns a boolean if a field has been set.

### GetSupportMaxAssocClient2g

`func (o *ApDevCapVO) GetSupportMaxAssocClient2g() int32`

GetSupportMaxAssocClient2g returns the SupportMaxAssocClient2g field if non-nil, zero value otherwise.

### GetSupportMaxAssocClient2gOk

`func (o *ApDevCapVO) GetSupportMaxAssocClient2gOk() (*int32, bool)`

GetSupportMaxAssocClient2gOk returns a tuple with the SupportMaxAssocClient2g field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportMaxAssocClient2g

`func (o *ApDevCapVO) SetSupportMaxAssocClient2g(v int32)`

SetSupportMaxAssocClient2g sets SupportMaxAssocClient2g field to given value.

### HasSupportMaxAssocClient2g

`func (o *ApDevCapVO) HasSupportMaxAssocClient2g() bool`

HasSupportMaxAssocClient2g returns a boolean if a field has been set.

### GetSupportMaxAssocClient5g

`func (o *ApDevCapVO) GetSupportMaxAssocClient5g() int32`

GetSupportMaxAssocClient5g returns the SupportMaxAssocClient5g field if non-nil, zero value otherwise.

### GetSupportMaxAssocClient5gOk

`func (o *ApDevCapVO) GetSupportMaxAssocClient5gOk() (*int32, bool)`

GetSupportMaxAssocClient5gOk returns a tuple with the SupportMaxAssocClient5g field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportMaxAssocClient5g

`func (o *ApDevCapVO) SetSupportMaxAssocClient5g(v int32)`

SetSupportMaxAssocClient5g sets SupportMaxAssocClient5g field to given value.

### HasSupportMaxAssocClient5g

`func (o *ApDevCapVO) HasSupportMaxAssocClient5g() bool`

HasSupportMaxAssocClient5g returns a boolean if a field has been set.

### GetSupportMaxAssocClient5g2

`func (o *ApDevCapVO) GetSupportMaxAssocClient5g2() int32`

GetSupportMaxAssocClient5g2 returns the SupportMaxAssocClient5g2 field if non-nil, zero value otherwise.

### GetSupportMaxAssocClient5g2Ok

`func (o *ApDevCapVO) GetSupportMaxAssocClient5g2Ok() (*int32, bool)`

GetSupportMaxAssocClient5g2Ok returns a tuple with the SupportMaxAssocClient5g2 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportMaxAssocClient5g2

`func (o *ApDevCapVO) SetSupportMaxAssocClient5g2(v int32)`

SetSupportMaxAssocClient5g2 sets SupportMaxAssocClient5g2 field to given value.

### HasSupportMaxAssocClient5g2

`func (o *ApDevCapVO) HasSupportMaxAssocClient5g2() bool`

HasSupportMaxAssocClient5g2 returns a boolean if a field has been set.

### GetSupportMaxAssocClient6g

`func (o *ApDevCapVO) GetSupportMaxAssocClient6g() int32`

GetSupportMaxAssocClient6g returns the SupportMaxAssocClient6g field if non-nil, zero value otherwise.

### GetSupportMaxAssocClient6gOk

`func (o *ApDevCapVO) GetSupportMaxAssocClient6gOk() (*int32, bool)`

GetSupportMaxAssocClient6gOk returns a tuple with the SupportMaxAssocClient6g field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportMaxAssocClient6g

`func (o *ApDevCapVO) SetSupportMaxAssocClient6g(v int32)`

SetSupportMaxAssocClient6g sets SupportMaxAssocClient6g field to given value.

### HasSupportMaxAssocClient6g

`func (o *ApDevCapVO) HasSupportMaxAssocClient6g() bool`

HasSupportMaxAssocClient6g returns a boolean if a field has been set.

### GetSupportMeshPriority

`func (o *ApDevCapVO) GetSupportMeshPriority() bool`

GetSupportMeshPriority returns the SupportMeshPriority field if non-nil, zero value otherwise.

### GetSupportMeshPriorityOk

`func (o *ApDevCapVO) GetSupportMeshPriorityOk() (*bool, bool)`

GetSupportMeshPriorityOk returns a tuple with the SupportMeshPriority field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportMeshPriority

`func (o *ApDevCapVO) SetSupportMeshPriority(v bool)`

SetSupportMeshPriority sets SupportMeshPriority field to given value.

### HasSupportMeshPriority

`func (o *ApDevCapVO) HasSupportMeshPriority() bool`

HasSupportMeshPriority returns a boolean if a field has been set.

### GetSupportMgtSsid2g

`func (o *ApDevCapVO) GetSupportMgtSsid2g() int32`

GetSupportMgtSsid2g returns the SupportMgtSsid2g field if non-nil, zero value otherwise.

### GetSupportMgtSsid2gOk

`func (o *ApDevCapVO) GetSupportMgtSsid2gOk() (*int32, bool)`

GetSupportMgtSsid2gOk returns a tuple with the SupportMgtSsid2g field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportMgtSsid2g

`func (o *ApDevCapVO) SetSupportMgtSsid2g(v int32)`

SetSupportMgtSsid2g sets SupportMgtSsid2g field to given value.

### HasSupportMgtSsid2g

`func (o *ApDevCapVO) HasSupportMgtSsid2g() bool`

HasSupportMgtSsid2g returns a boolean if a field has been set.

### GetSupportMgtSsid5g

`func (o *ApDevCapVO) GetSupportMgtSsid5g() int32`

GetSupportMgtSsid5g returns the SupportMgtSsid5g field if non-nil, zero value otherwise.

### GetSupportMgtSsid5gOk

`func (o *ApDevCapVO) GetSupportMgtSsid5gOk() (*int32, bool)`

GetSupportMgtSsid5gOk returns a tuple with the SupportMgtSsid5g field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportMgtSsid5g

`func (o *ApDevCapVO) SetSupportMgtSsid5g(v int32)`

SetSupportMgtSsid5g sets SupportMgtSsid5g field to given value.

### HasSupportMgtSsid5g

`func (o *ApDevCapVO) HasSupportMgtSsid5g() bool`

HasSupportMgtSsid5g returns a boolean if a field has been set.

### GetSupportMgtSsid5g2

`func (o *ApDevCapVO) GetSupportMgtSsid5g2() int32`

GetSupportMgtSsid5g2 returns the SupportMgtSsid5g2 field if non-nil, zero value otherwise.

### GetSupportMgtSsid5g2Ok

`func (o *ApDevCapVO) GetSupportMgtSsid5g2Ok() (*int32, bool)`

GetSupportMgtSsid5g2Ok returns a tuple with the SupportMgtSsid5g2 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportMgtSsid5g2

`func (o *ApDevCapVO) SetSupportMgtSsid5g2(v int32)`

SetSupportMgtSsid5g2 sets SupportMgtSsid5g2 field to given value.

### HasSupportMgtSsid5g2

`func (o *ApDevCapVO) HasSupportMgtSsid5g2() bool`

HasSupportMgtSsid5g2 returns a boolean if a field has been set.

### GetSupportMgtSsid6g

`func (o *ApDevCapVO) GetSupportMgtSsid6g() int32`

GetSupportMgtSsid6g returns the SupportMgtSsid6g field if non-nil, zero value otherwise.

### GetSupportMgtSsid6gOk

`func (o *ApDevCapVO) GetSupportMgtSsid6gOk() (*int32, bool)`

GetSupportMgtSsid6gOk returns a tuple with the SupportMgtSsid6g field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportMgtSsid6g

`func (o *ApDevCapVO) SetSupportMgtSsid6g(v int32)`

SetSupportMgtSsid6g sets SupportMgtSsid6g field to given value.

### HasSupportMgtSsid6g

`func (o *ApDevCapVO) HasSupportMgtSsid6g() bool`

HasSupportMgtSsid6g returns a boolean if a field has been set.

### GetSupportMloMesh

`func (o *ApDevCapVO) GetSupportMloMesh() int32`

GetSupportMloMesh returns the SupportMloMesh field if non-nil, zero value otherwise.

### GetSupportMloMeshOk

`func (o *ApDevCapVO) GetSupportMloMeshOk() (*int32, bool)`

GetSupportMloMeshOk returns a tuple with the SupportMloMesh field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportMloMesh

`func (o *ApDevCapVO) SetSupportMloMesh(v int32)`

SetSupportMloMesh sets SupportMloMesh field to given value.

### HasSupportMloMesh

`func (o *ApDevCapVO) HasSupportMloMesh() bool`

HasSupportMloMesh returns a boolean if a field has been set.

### GetSupportOFDMA2g

`func (o *ApDevCapVO) GetSupportOFDMA2g() bool`

GetSupportOFDMA2g returns the SupportOFDMA2g field if non-nil, zero value otherwise.

### GetSupportOFDMA2gOk

`func (o *ApDevCapVO) GetSupportOFDMA2gOk() (*bool, bool)`

GetSupportOFDMA2gOk returns a tuple with the SupportOFDMA2g field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportOFDMA2g

`func (o *ApDevCapVO) SetSupportOFDMA2g(v bool)`

SetSupportOFDMA2g sets SupportOFDMA2g field to given value.

### HasSupportOFDMA2g

`func (o *ApDevCapVO) HasSupportOFDMA2g() bool`

HasSupportOFDMA2g returns a boolean if a field has been set.

### GetSupportOFDMA5g

`func (o *ApDevCapVO) GetSupportOFDMA5g() bool`

GetSupportOFDMA5g returns the SupportOFDMA5g field if non-nil, zero value otherwise.

### GetSupportOFDMA5gOk

`func (o *ApDevCapVO) GetSupportOFDMA5gOk() (*bool, bool)`

GetSupportOFDMA5gOk returns a tuple with the SupportOFDMA5g field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportOFDMA5g

`func (o *ApDevCapVO) SetSupportOFDMA5g(v bool)`

SetSupportOFDMA5g sets SupportOFDMA5g field to given value.

### HasSupportOFDMA5g

`func (o *ApDevCapVO) HasSupportOFDMA5g() bool`

HasSupportOFDMA5g returns a boolean if a field has been set.

### GetSupportOFDMA5g2

`func (o *ApDevCapVO) GetSupportOFDMA5g2() bool`

GetSupportOFDMA5g2 returns the SupportOFDMA5g2 field if non-nil, zero value otherwise.

### GetSupportOFDMA5g2Ok

`func (o *ApDevCapVO) GetSupportOFDMA5g2Ok() (*bool, bool)`

GetSupportOFDMA5g2Ok returns a tuple with the SupportOFDMA5g2 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportOFDMA5g2

`func (o *ApDevCapVO) SetSupportOFDMA5g2(v bool)`

SetSupportOFDMA5g2 sets SupportOFDMA5g2 field to given value.

### HasSupportOFDMA5g2

`func (o *ApDevCapVO) HasSupportOFDMA5g2() bool`

HasSupportOFDMA5g2 returns a boolean if a field has been set.

### GetSupportOFDMA6g

`func (o *ApDevCapVO) GetSupportOFDMA6g() bool`

GetSupportOFDMA6g returns the SupportOFDMA6g field if non-nil, zero value otherwise.

### GetSupportOFDMA6gOk

`func (o *ApDevCapVO) GetSupportOFDMA6gOk() (*bool, bool)`

GetSupportOFDMA6gOk returns a tuple with the SupportOFDMA6g field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportOFDMA6g

`func (o *ApDevCapVO) SetSupportOFDMA6g(v bool)`

SetSupportOFDMA6g sets SupportOFDMA6g field to given value.

### HasSupportOFDMA6g

`func (o *ApDevCapVO) HasSupportOFDMA6g() bool`

HasSupportOFDMA6g returns a boolean if a field has been set.

### GetSupportOTACapture

`func (o *ApDevCapVO) GetSupportOTACapture() bool`

GetSupportOTACapture returns the SupportOTACapture field if non-nil, zero value otherwise.

### GetSupportOTACaptureOk

`func (o *ApDevCapVO) GetSupportOTACaptureOk() (*bool, bool)`

GetSupportOTACaptureOk returns a tuple with the SupportOTACapture field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportOTACapture

`func (o *ApDevCapVO) SetSupportOTACapture(v bool)`

SetSupportOTACapture sets SupportOTACapture field to given value.

### HasSupportOTACapture

`func (o *ApDevCapVO) HasSupportOTACapture() bool`

HasSupportOTACapture returns a boolean if a field has been set.

### GetSupportP2pRoleEdit

`func (o *ApDevCapVO) GetSupportP2pRoleEdit() bool`

GetSupportP2pRoleEdit returns the SupportP2pRoleEdit field if non-nil, zero value otherwise.

### GetSupportP2pRoleEditOk

`func (o *ApDevCapVO) GetSupportP2pRoleEditOk() (*bool, bool)`

GetSupportP2pRoleEditOk returns a tuple with the SupportP2pRoleEdit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportP2pRoleEdit

`func (o *ApDevCapVO) SetSupportP2pRoleEdit(v bool)`

SetSupportP2pRoleEdit sets SupportP2pRoleEdit field to given value.

### HasSupportP2pRoleEdit

`func (o *ApDevCapVO) HasSupportP2pRoleEdit() bool`

HasSupportP2pRoleEdit returns a boolean if a field has been set.

### GetSupportPa

`func (o *ApDevCapVO) GetSupportPa() int32`

GetSupportPa returns the SupportPa field if non-nil, zero value otherwise.

### GetSupportPaOk

`func (o *ApDevCapVO) GetSupportPaOk() (*int32, bool)`

GetSupportPaOk returns a tuple with the SupportPa field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportPa

`func (o *ApDevCapVO) SetSupportPa(v int32)`

SetSupportPa sets SupportPa field to given value.

### HasSupportPa

`func (o *ApDevCapVO) HasSupportPa() bool`

HasSupportPa returns a boolean if a field has been set.

### GetSupportPoeInputStatus

`func (o *ApDevCapVO) GetSupportPoeInputStatus() bool`

GetSupportPoeInputStatus returns the SupportPoeInputStatus field if non-nil, zero value otherwise.

### GetSupportPoeInputStatusOk

`func (o *ApDevCapVO) GetSupportPoeInputStatusOk() (*bool, bool)`

GetSupportPoeInputStatusOk returns a tuple with the SupportPoeInputStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportPoeInputStatus

`func (o *ApDevCapVO) SetSupportPoeInputStatus(v bool)`

SetSupportPoeInputStatus sets SupportPoeInputStatus field to given value.

### HasSupportPoeInputStatus

`func (o *ApDevCapVO) HasSupportPoeInputStatus() bool`

HasSupportPoeInputStatus returns a boolean if a field has been set.

### GetSupportPoeOutIndependent

`func (o *ApDevCapVO) GetSupportPoeOutIndependent() bool`

GetSupportPoeOutIndependent returns the SupportPoeOutIndependent field if non-nil, zero value otherwise.

### GetSupportPoeOutIndependentOk

`func (o *ApDevCapVO) GetSupportPoeOutIndependentOk() (*bool, bool)`

GetSupportPoeOutIndependentOk returns a tuple with the SupportPoeOutIndependent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportPoeOutIndependent

`func (o *ApDevCapVO) SetSupportPoeOutIndependent(v bool)`

SetSupportPoeOutIndependent sets SupportPoeOutIndependent field to given value.

### HasSupportPoeOutIndependent

`func (o *ApDevCapVO) HasSupportPoeOutIndependent() bool`

HasSupportPoeOutIndependent returns a boolean if a field has been set.

### GetSupportPortStatus

`func (o *ApDevCapVO) GetSupportPortStatus() bool`

GetSupportPortStatus returns the SupportPortStatus field if non-nil, zero value otherwise.

### GetSupportPortStatusOk

`func (o *ApDevCapVO) GetSupportPortStatusOk() (*bool, bool)`

GetSupportPortStatusOk returns a tuple with the SupportPortStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportPortStatus

`func (o *ApDevCapVO) SetSupportPortStatus(v bool)`

SetSupportPortStatus sets SupportPortStatus field to given value.

### HasSupportPortStatus

`func (o *ApDevCapVO) HasSupportPortStatus() bool`

HasSupportPortStatus returns a boolean if a field has been set.

### GetSupportQos

`func (o *ApDevCapVO) GetSupportQos() bool`

GetSupportQos returns the SupportQos field if non-nil, zero value otherwise.

### GetSupportQosOk

`func (o *ApDevCapVO) GetSupportQosOk() (*bool, bool)`

GetSupportQosOk returns a tuple with the SupportQos field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportQos

`func (o *ApDevCapVO) SetSupportQos(v bool)`

SetSupportQos sets SupportQos field to given value.

### HasSupportQos

`func (o *ApDevCapVO) HasSupportQos() bool`

HasSupportQos returns a boolean if a field has been set.

### GetSupportRFscan2g

`func (o *ApDevCapVO) GetSupportRFscan2g() bool`

GetSupportRFscan2g returns the SupportRFscan2g field if non-nil, zero value otherwise.

### GetSupportRFscan2gOk

`func (o *ApDevCapVO) GetSupportRFscan2gOk() (*bool, bool)`

GetSupportRFscan2gOk returns a tuple with the SupportRFscan2g field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportRFscan2g

`func (o *ApDevCapVO) SetSupportRFscan2g(v bool)`

SetSupportRFscan2g sets SupportRFscan2g field to given value.

### HasSupportRFscan2g

`func (o *ApDevCapVO) HasSupportRFscan2g() bool`

HasSupportRFscan2g returns a boolean if a field has been set.

### GetSupportRFscan5g

`func (o *ApDevCapVO) GetSupportRFscan5g() bool`

GetSupportRFscan5g returns the SupportRFscan5g field if non-nil, zero value otherwise.

### GetSupportRFscan5gOk

`func (o *ApDevCapVO) GetSupportRFscan5gOk() (*bool, bool)`

GetSupportRFscan5gOk returns a tuple with the SupportRFscan5g field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportRFscan5g

`func (o *ApDevCapVO) SetSupportRFscan5g(v bool)`

SetSupportRFscan5g sets SupportRFscan5g field to given value.

### HasSupportRFscan5g

`func (o *ApDevCapVO) HasSupportRFscan5g() bool`

HasSupportRFscan5g returns a boolean if a field has been set.

### GetSupportRFscan5g2

`func (o *ApDevCapVO) GetSupportRFscan5g2() bool`

GetSupportRFscan5g2 returns the SupportRFscan5g2 field if non-nil, zero value otherwise.

### GetSupportRFscan5g2Ok

`func (o *ApDevCapVO) GetSupportRFscan5g2Ok() (*bool, bool)`

GetSupportRFscan5g2Ok returns a tuple with the SupportRFscan5g2 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportRFscan5g2

`func (o *ApDevCapVO) SetSupportRFscan5g2(v bool)`

SetSupportRFscan5g2 sets SupportRFscan5g2 field to given value.

### HasSupportRFscan5g2

`func (o *ApDevCapVO) HasSupportRFscan5g2() bool`

HasSupportRFscan5g2 returns a boolean if a field has been set.

### GetSupportRFscan6g

`func (o *ApDevCapVO) GetSupportRFscan6g() bool`

GetSupportRFscan6g returns the SupportRFscan6g field if non-nil, zero value otherwise.

### GetSupportRFscan6gOk

`func (o *ApDevCapVO) GetSupportRFscan6gOk() (*bool, bool)`

GetSupportRFscan6gOk returns a tuple with the SupportRFscan6g field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportRFscan6g

`func (o *ApDevCapVO) SetSupportRFscan6g(v bool)`

SetSupportRFscan6g sets SupportRFscan6g field to given value.

### HasSupportRFscan6g

`func (o *ApDevCapVO) HasSupportRFscan6g() bool`

HasSupportRFscan6g returns a boolean if a field has been set.

### GetSupportRadioMode2g

`func (o *ApDevCapVO) GetSupportRadioMode2g() int32`

GetSupportRadioMode2g returns the SupportRadioMode2g field if non-nil, zero value otherwise.

### GetSupportRadioMode2gOk

`func (o *ApDevCapVO) GetSupportRadioMode2gOk() (*int32, bool)`

GetSupportRadioMode2gOk returns a tuple with the SupportRadioMode2g field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportRadioMode2g

`func (o *ApDevCapVO) SetSupportRadioMode2g(v int32)`

SetSupportRadioMode2g sets SupportRadioMode2g field to given value.

### HasSupportRadioMode2g

`func (o *ApDevCapVO) HasSupportRadioMode2g() bool`

HasSupportRadioMode2g returns a boolean if a field has been set.

### GetSupportRadioMode5g

`func (o *ApDevCapVO) GetSupportRadioMode5g() int32`

GetSupportRadioMode5g returns the SupportRadioMode5g field if non-nil, zero value otherwise.

### GetSupportRadioMode5gOk

`func (o *ApDevCapVO) GetSupportRadioMode5gOk() (*int32, bool)`

GetSupportRadioMode5gOk returns a tuple with the SupportRadioMode5g field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportRadioMode5g

`func (o *ApDevCapVO) SetSupportRadioMode5g(v int32)`

SetSupportRadioMode5g sets SupportRadioMode5g field to given value.

### HasSupportRadioMode5g

`func (o *ApDevCapVO) HasSupportRadioMode5g() bool`

HasSupportRadioMode5g returns a boolean if a field has been set.

### GetSupportRadioMode6g

`func (o *ApDevCapVO) GetSupportRadioMode6g() int32`

GetSupportRadioMode6g returns the SupportRadioMode6g field if non-nil, zero value otherwise.

### GetSupportRadioMode6gOk

`func (o *ApDevCapVO) GetSupportRadioMode6gOk() (*int32, bool)`

GetSupportRadioMode6gOk returns a tuple with the SupportRadioMode6g field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportRadioMode6g

`func (o *ApDevCapVO) SetSupportRadioMode6g(v int32)`

SetSupportRadioMode6g sets SupportRadioMode6g field to given value.

### HasSupportRadioMode6g

`func (o *ApDevCapVO) HasSupportRadioMode6g() bool`

HasSupportRadioMode6g returns a boolean if a field has been set.

### GetSupportReportEffectSsid

`func (o *ApDevCapVO) GetSupportReportEffectSsid() bool`

GetSupportReportEffectSsid returns the SupportReportEffectSsid field if non-nil, zero value otherwise.

### GetSupportReportEffectSsidOk

`func (o *ApDevCapVO) GetSupportReportEffectSsidOk() (*bool, bool)`

GetSupportReportEffectSsidOk returns a tuple with the SupportReportEffectSsid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportReportEffectSsid

`func (o *ApDevCapVO) SetSupportReportEffectSsid(v bool)`

SetSupportReportEffectSsid sets SupportReportEffectSsid field to given value.

### HasSupportReportEffectSsid

`func (o *ApDevCapVO) HasSupportReportEffectSsid() bool`

HasSupportReportEffectSsid returns a boolean if a field has been set.

### GetSupportRssi

`func (o *ApDevCapVO) GetSupportRssi() bool`

GetSupportRssi returns the SupportRssi field if non-nil, zero value otherwise.

### GetSupportRssiOk

`func (o *ApDevCapVO) GetSupportRssiOk() (*bool, bool)`

GetSupportRssiOk returns a tuple with the SupportRssi field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportRssi

`func (o *ApDevCapVO) SetSupportRssi(v bool)`

SetSupportRssi sets SupportRssi field to given value.

### HasSupportRssi

`func (o *ApDevCapVO) HasSupportRssi() bool`

HasSupportRssi returns a boolean if a field has been set.

### GetSupportRunningConfig

`func (o *ApDevCapVO) GetSupportRunningConfig() bool`

GetSupportRunningConfig returns the SupportRunningConfig field if non-nil, zero value otherwise.

### GetSupportRunningConfigOk

`func (o *ApDevCapVO) GetSupportRunningConfigOk() (*bool, bool)`

GetSupportRunningConfigOk returns a tuple with the SupportRunningConfig field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportRunningConfig

`func (o *ApDevCapVO) SetSupportRunningConfig(v bool)`

SetSupportRunningConfig sets SupportRunningConfig field to given value.

### HasSupportRunningConfig

`func (o *ApDevCapVO) HasSupportRunningConfig() bool`

HasSupportRunningConfig returns a boolean if a field has been set.

### GetSupportScanRadio

`func (o *ApDevCapVO) GetSupportScanRadio() bool`

GetSupportScanRadio returns the SupportScanRadio field if non-nil, zero value otherwise.

### GetSupportScanRadioOk

`func (o *ApDevCapVO) GetSupportScanRadioOk() (*bool, bool)`

GetSupportScanRadioOk returns a tuple with the SupportScanRadio field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportScanRadio

`func (o *ApDevCapVO) SetSupportScanRadio(v bool)`

SetSupportScanRadio sets SupportScanRadio field to given value.

### HasSupportScanRadio

`func (o *ApDevCapVO) HasSupportScanRadio() bool`

HasSupportScanRadio returns a boolean if a field has been set.

### GetSupportSingleBandRFScan

`func (o *ApDevCapVO) GetSupportSingleBandRFScan() bool`

GetSupportSingleBandRFScan returns the SupportSingleBandRFScan field if non-nil, zero value otherwise.

### GetSupportSingleBandRFScanOk

`func (o *ApDevCapVO) GetSupportSingleBandRFScanOk() (*bool, bool)`

GetSupportSingleBandRFScanOk returns a tuple with the SupportSingleBandRFScan field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportSingleBandRFScan

`func (o *ApDevCapVO) SetSupportSingleBandRFScan(v bool)`

SetSupportSingleBandRFScan sets SupportSingleBandRFScan field to given value.

### HasSupportSingleBandRFScan

`func (o *ApDevCapVO) HasSupportSingleBandRFScan() bool`

HasSupportSingleBandRFScan returns a boolean if a field has been set.

### GetSupportSpeedTest

`func (o *ApDevCapVO) GetSupportSpeedTest() bool`

GetSupportSpeedTest returns the SupportSpeedTest field if non-nil, zero value otherwise.

### GetSupportSpeedTestOk

`func (o *ApDevCapVO) GetSupportSpeedTestOk() (*bool, bool)`

GetSupportSpeedTestOk returns a tuple with the SupportSpeedTest field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportSpeedTest

`func (o *ApDevCapVO) SetSupportSpeedTest(v bool)`

SetSupportSpeedTest sets SupportSpeedTest field to given value.

### HasSupportSpeedTest

`func (o *ApDevCapVO) HasSupportSpeedTest() bool`

HasSupportSpeedTest returns a boolean if a field has been set.

### GetSupportStreamCapture

`func (o *ApDevCapVO) GetSupportStreamCapture() bool`

GetSupportStreamCapture returns the SupportStreamCapture field if non-nil, zero value otherwise.

### GetSupportStreamCaptureOk

`func (o *ApDevCapVO) GetSupportStreamCaptureOk() (*bool, bool)`

GetSupportStreamCaptureOk returns a tuple with the SupportStreamCapture field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportStreamCapture

`func (o *ApDevCapVO) SetSupportStreamCapture(v bool)`

SetSupportStreamCapture sets SupportStreamCapture field to given value.

### HasSupportStreamCapture

`func (o *ApDevCapVO) HasSupportStreamCapture() bool`

HasSupportStreamCapture returns a boolean if a field has been set.

### GetSupportTrunkSetting

`func (o *ApDevCapVO) GetSupportTrunkSetting() bool`

GetSupportTrunkSetting returns the SupportTrunkSetting field if non-nil, zero value otherwise.

### GetSupportTrunkSettingOk

`func (o *ApDevCapVO) GetSupportTrunkSettingOk() (*bool, bool)`

GetSupportTrunkSettingOk returns a tuple with the SupportTrunkSetting field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportTrunkSetting

`func (o *ApDevCapVO) SetSupportTrunkSetting(v bool)`

SetSupportTrunkSetting sets SupportTrunkSetting field to given value.

### HasSupportTrunkSetting

`func (o *ApDevCapVO) HasSupportTrunkSetting() bool`

HasSupportTrunkSetting returns a boolean if a field has been set.

### GetSupportUplink

`func (o *ApDevCapVO) GetSupportUplink() bool`

GetSupportUplink returns the SupportUplink field if non-nil, zero value otherwise.

### GetSupportUplinkOk

`func (o *ApDevCapVO) GetSupportUplinkOk() (*bool, bool)`

GetSupportUplinkOk returns a tuple with the SupportUplink field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportUplink

`func (o *ApDevCapVO) SetSupportUplink(v bool)`

SetSupportUplink sets SupportUplink field to given value.

### HasSupportUplink

`func (o *ApDevCapVO) HasSupportUplink() bool`

HasSupportUplink returns a boolean if a field has been set.

### GetSupportVoip

`func (o *ApDevCapVO) GetSupportVoip() bool`

GetSupportVoip returns the SupportVoip field if non-nil, zero value otherwise.

### GetSupportVoipOk

`func (o *ApDevCapVO) GetSupportVoipOk() (*bool, bool)`

GetSupportVoipOk returns a tuple with the SupportVoip field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportVoip

`func (o *ApDevCapVO) SetSupportVoip(v bool)`

SetSupportVoip sets SupportVoip field to given value.

### HasSupportVoip

`func (o *ApDevCapVO) HasSupportVoip() bool`

HasSupportVoip returns a boolean if a field has been set.

### GetSupportVoipVlanSetting

`func (o *ApDevCapVO) GetSupportVoipVlanSetting() bool`

GetSupportVoipVlanSetting returns the SupportVoipVlanSetting field if non-nil, zero value otherwise.

### GetSupportVoipVlanSettingOk

`func (o *ApDevCapVO) GetSupportVoipVlanSettingOk() (*bool, bool)`

GetSupportVoipVlanSettingOk returns a tuple with the SupportVoipVlanSetting field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportVoipVlanSetting

`func (o *ApDevCapVO) SetSupportVoipVlanSetting(v bool)`

SetSupportVoipVlanSetting sets SupportVoipVlanSetting field to given value.

### HasSupportVoipVlanSetting

`func (o *ApDevCapVO) HasSupportVoipVlanSetting() bool`

HasSupportVoipVlanSetting returns a boolean if a field has been set.

### GetSupportWifiControl

`func (o *ApDevCapVO) GetSupportWifiControl() bool`

GetSupportWifiControl returns the SupportWifiControl field if non-nil, zero value otherwise.

### GetSupportWifiControlOk

`func (o *ApDevCapVO) GetSupportWifiControlOk() (*bool, bool)`

GetSupportWifiControlOk returns a tuple with the SupportWifiControl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportWifiControl

`func (o *ApDevCapVO) SetSupportWifiControl(v bool)`

SetSupportWifiControl sets SupportWifiControl field to given value.

### HasSupportWifiControl

`func (o *ApDevCapVO) HasSupportWifiControl() bool`

HasSupportWifiControl returns a boolean if a field has been set.

### GetSupportWirelessAdvanced

`func (o *ApDevCapVO) GetSupportWirelessAdvanced() bool`

GetSupportWirelessAdvanced returns the SupportWirelessAdvanced field if non-nil, zero value otherwise.

### GetSupportWirelessAdvancedOk

`func (o *ApDevCapVO) GetSupportWirelessAdvancedOk() (*bool, bool)`

GetSupportWirelessAdvancedOk returns a tuple with the SupportWirelessAdvanced field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportWirelessAdvanced

`func (o *ApDevCapVO) SetSupportWirelessAdvanced(v bool)`

SetSupportWirelessAdvanced sets SupportWirelessAdvanced field to given value.

### HasSupportWirelessAdvanced

`func (o *ApDevCapVO) HasSupportWirelessAdvanced() bool`

HasSupportWirelessAdvanced returns a boolean if a field has been set.

### GetVoipPorts

`func (o *ApDevCapVO) GetVoipPorts() []string`

GetVoipPorts returns the VoipPorts field if non-nil, zero value otherwise.

### GetVoipPortsOk

`func (o *ApDevCapVO) GetVoipPortsOk() (*[]string, bool)`

GetVoipPortsOk returns a tuple with the VoipPorts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVoipPorts

`func (o *ApDevCapVO) SetVoipPorts(v []string)`

SetVoipPorts sets VoipPorts field to given value.

### HasVoipPorts

`func (o *ApDevCapVO) HasVoipPorts() bool`

HasVoipPorts returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


