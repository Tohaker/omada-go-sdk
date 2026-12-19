# PortSecurityLldpVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**LldpMode** | Pointer to **int32** | Port Security based on LLDP parameter [lldpMode] should be 0, 1. 0: disabled, 1: enabled. | [optional] 
**PortSecurityLldpCustomSettings** | Pointer to [**[]PortSecurityLldpCustomVO**](PortSecurityLldpCustomVO.md) | Port Security LLDP custom settings, up to 8 entries. Should not be empty when lldpMode is 1 (enabled); entries with the same lldpType, lldpSubtype and lldpValue should not be duplicated. | [optional] 

## Methods

### NewPortSecurityLldpVO

`func NewPortSecurityLldpVO() *PortSecurityLldpVO`

NewPortSecurityLldpVO instantiates a new PortSecurityLldpVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPortSecurityLldpVOWithDefaults

`func NewPortSecurityLldpVOWithDefaults() *PortSecurityLldpVO`

NewPortSecurityLldpVOWithDefaults instantiates a new PortSecurityLldpVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLldpMode

`func (o *PortSecurityLldpVO) GetLldpMode() int32`

GetLldpMode returns the LldpMode field if non-nil, zero value otherwise.

### GetLldpModeOk

`func (o *PortSecurityLldpVO) GetLldpModeOk() (*int32, bool)`

GetLldpModeOk returns a tuple with the LldpMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLldpMode

`func (o *PortSecurityLldpVO) SetLldpMode(v int32)`

SetLldpMode sets LldpMode field to given value.

### HasLldpMode

`func (o *PortSecurityLldpVO) HasLldpMode() bool`

HasLldpMode returns a boolean if a field has been set.

### GetPortSecurityLldpCustomSettings

`func (o *PortSecurityLldpVO) GetPortSecurityLldpCustomSettings() []PortSecurityLldpCustomVO`

GetPortSecurityLldpCustomSettings returns the PortSecurityLldpCustomSettings field if non-nil, zero value otherwise.

### GetPortSecurityLldpCustomSettingsOk

`func (o *PortSecurityLldpVO) GetPortSecurityLldpCustomSettingsOk() (*[]PortSecurityLldpCustomVO, bool)`

GetPortSecurityLldpCustomSettingsOk returns a tuple with the PortSecurityLldpCustomSettings field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPortSecurityLldpCustomSettings

`func (o *PortSecurityLldpVO) SetPortSecurityLldpCustomSettings(v []PortSecurityLldpCustomVO)`

SetPortSecurityLldpCustomSettings sets PortSecurityLldpCustomSettings field to given value.

### HasPortSecurityLldpCustomSettings

`func (o *PortSecurityLldpVO) HasPortSecurityLldpCustomSettings() bool`

HasPortSecurityLldpCustomSettings returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


