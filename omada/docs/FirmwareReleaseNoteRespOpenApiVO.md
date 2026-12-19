# FirmwareReleaseNoteRespOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Channel** | Pointer to **int32** | Channel should be a value as follows: 0: Stable; 1: Release candidate; 2: Beta. | [optional] 
**ReleaseNote** | Pointer to **string** | release note of the firmware. | [optional] 
**VersionHistoryLink** | Pointer to **string** | Link to visit the version history of the firmware. | [optional] 

## Methods

### NewFirmwareReleaseNoteRespOpenApiVO

`func NewFirmwareReleaseNoteRespOpenApiVO() *FirmwareReleaseNoteRespOpenApiVO`

NewFirmwareReleaseNoteRespOpenApiVO instantiates a new FirmwareReleaseNoteRespOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewFirmwareReleaseNoteRespOpenApiVOWithDefaults

`func NewFirmwareReleaseNoteRespOpenApiVOWithDefaults() *FirmwareReleaseNoteRespOpenApiVO`

NewFirmwareReleaseNoteRespOpenApiVOWithDefaults instantiates a new FirmwareReleaseNoteRespOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetChannel

`func (o *FirmwareReleaseNoteRespOpenApiVO) GetChannel() int32`

GetChannel returns the Channel field if non-nil, zero value otherwise.

### GetChannelOk

`func (o *FirmwareReleaseNoteRespOpenApiVO) GetChannelOk() (*int32, bool)`

GetChannelOk returns a tuple with the Channel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannel

`func (o *FirmwareReleaseNoteRespOpenApiVO) SetChannel(v int32)`

SetChannel sets Channel field to given value.

### HasChannel

`func (o *FirmwareReleaseNoteRespOpenApiVO) HasChannel() bool`

HasChannel returns a boolean if a field has been set.

### GetReleaseNote

`func (o *FirmwareReleaseNoteRespOpenApiVO) GetReleaseNote() string`

GetReleaseNote returns the ReleaseNote field if non-nil, zero value otherwise.

### GetReleaseNoteOk

`func (o *FirmwareReleaseNoteRespOpenApiVO) GetReleaseNoteOk() (*string, bool)`

GetReleaseNoteOk returns a tuple with the ReleaseNote field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReleaseNote

`func (o *FirmwareReleaseNoteRespOpenApiVO) SetReleaseNote(v string)`

SetReleaseNote sets ReleaseNote field to given value.

### HasReleaseNote

`func (o *FirmwareReleaseNoteRespOpenApiVO) HasReleaseNote() bool`

HasReleaseNote returns a boolean if a field has been set.

### GetVersionHistoryLink

`func (o *FirmwareReleaseNoteRespOpenApiVO) GetVersionHistoryLink() string`

GetVersionHistoryLink returns the VersionHistoryLink field if non-nil, zero value otherwise.

### GetVersionHistoryLinkOk

`func (o *FirmwareReleaseNoteRespOpenApiVO) GetVersionHistoryLinkOk() (*string, bool)`

GetVersionHistoryLinkOk returns a tuple with the VersionHistoryLink field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersionHistoryLink

`func (o *FirmwareReleaseNoteRespOpenApiVO) SetVersionHistoryLink(v string)`

SetVersionHistoryLink sets VersionHistoryLink field to given value.

### HasVersionHistoryLink

`func (o *FirmwareReleaseNoteRespOpenApiVO) HasVersionHistoryLink() bool`

HasVersionHistoryLink returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


