# ApOverrideAuditLogVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**GlobalSsid** | Pointer to **string** | Global SSID. | [optional] 
**NewSsidName** | Pointer to **string** | SSID name after modification. | [optional] 
**NewVlanId** | Pointer to **string** | VLAN ID after modification. | [optional] 
**OldSsidName** | Pointer to **string** | SSID name before modification. | [optional] 
**OldVlanId** | Pointer to **string** | VLAN ID before modification. | [optional] 
**PasswordModified** | Pointer to **bool** | Whether the password was modified. | [optional] 
**SsidNameModified** | Pointer to **bool** | Whether the SSID name was modified. | [optional] 
**VlanIdModified** | Pointer to **bool** | Whether the VLAN ID was modified. | [optional] 

## Methods

### NewApOverrideAuditLogVO

`func NewApOverrideAuditLogVO() *ApOverrideAuditLogVO`

NewApOverrideAuditLogVO instantiates a new ApOverrideAuditLogVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApOverrideAuditLogVOWithDefaults

`func NewApOverrideAuditLogVOWithDefaults() *ApOverrideAuditLogVO`

NewApOverrideAuditLogVOWithDefaults instantiates a new ApOverrideAuditLogVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetGlobalSsid

`func (o *ApOverrideAuditLogVO) GetGlobalSsid() string`

GetGlobalSsid returns the GlobalSsid field if non-nil, zero value otherwise.

### GetGlobalSsidOk

`func (o *ApOverrideAuditLogVO) GetGlobalSsidOk() (*string, bool)`

GetGlobalSsidOk returns a tuple with the GlobalSsid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGlobalSsid

`func (o *ApOverrideAuditLogVO) SetGlobalSsid(v string)`

SetGlobalSsid sets GlobalSsid field to given value.

### HasGlobalSsid

`func (o *ApOverrideAuditLogVO) HasGlobalSsid() bool`

HasGlobalSsid returns a boolean if a field has been set.

### GetNewSsidName

`func (o *ApOverrideAuditLogVO) GetNewSsidName() string`

GetNewSsidName returns the NewSsidName field if non-nil, zero value otherwise.

### GetNewSsidNameOk

`func (o *ApOverrideAuditLogVO) GetNewSsidNameOk() (*string, bool)`

GetNewSsidNameOk returns a tuple with the NewSsidName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNewSsidName

`func (o *ApOverrideAuditLogVO) SetNewSsidName(v string)`

SetNewSsidName sets NewSsidName field to given value.

### HasNewSsidName

`func (o *ApOverrideAuditLogVO) HasNewSsidName() bool`

HasNewSsidName returns a boolean if a field has been set.

### GetNewVlanId

`func (o *ApOverrideAuditLogVO) GetNewVlanId() string`

GetNewVlanId returns the NewVlanId field if non-nil, zero value otherwise.

### GetNewVlanIdOk

`func (o *ApOverrideAuditLogVO) GetNewVlanIdOk() (*string, bool)`

GetNewVlanIdOk returns a tuple with the NewVlanId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNewVlanId

`func (o *ApOverrideAuditLogVO) SetNewVlanId(v string)`

SetNewVlanId sets NewVlanId field to given value.

### HasNewVlanId

`func (o *ApOverrideAuditLogVO) HasNewVlanId() bool`

HasNewVlanId returns a boolean if a field has been set.

### GetOldSsidName

`func (o *ApOverrideAuditLogVO) GetOldSsidName() string`

GetOldSsidName returns the OldSsidName field if non-nil, zero value otherwise.

### GetOldSsidNameOk

`func (o *ApOverrideAuditLogVO) GetOldSsidNameOk() (*string, bool)`

GetOldSsidNameOk returns a tuple with the OldSsidName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOldSsidName

`func (o *ApOverrideAuditLogVO) SetOldSsidName(v string)`

SetOldSsidName sets OldSsidName field to given value.

### HasOldSsidName

`func (o *ApOverrideAuditLogVO) HasOldSsidName() bool`

HasOldSsidName returns a boolean if a field has been set.

### GetOldVlanId

`func (o *ApOverrideAuditLogVO) GetOldVlanId() string`

GetOldVlanId returns the OldVlanId field if non-nil, zero value otherwise.

### GetOldVlanIdOk

`func (o *ApOverrideAuditLogVO) GetOldVlanIdOk() (*string, bool)`

GetOldVlanIdOk returns a tuple with the OldVlanId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOldVlanId

`func (o *ApOverrideAuditLogVO) SetOldVlanId(v string)`

SetOldVlanId sets OldVlanId field to given value.

### HasOldVlanId

`func (o *ApOverrideAuditLogVO) HasOldVlanId() bool`

HasOldVlanId returns a boolean if a field has been set.

### GetPasswordModified

`func (o *ApOverrideAuditLogVO) GetPasswordModified() bool`

GetPasswordModified returns the PasswordModified field if non-nil, zero value otherwise.

### GetPasswordModifiedOk

`func (o *ApOverrideAuditLogVO) GetPasswordModifiedOk() (*bool, bool)`

GetPasswordModifiedOk returns a tuple with the PasswordModified field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPasswordModified

`func (o *ApOverrideAuditLogVO) SetPasswordModified(v bool)`

SetPasswordModified sets PasswordModified field to given value.

### HasPasswordModified

`func (o *ApOverrideAuditLogVO) HasPasswordModified() bool`

HasPasswordModified returns a boolean if a field has been set.

### GetSsidNameModified

`func (o *ApOverrideAuditLogVO) GetSsidNameModified() bool`

GetSsidNameModified returns the SsidNameModified field if non-nil, zero value otherwise.

### GetSsidNameModifiedOk

`func (o *ApOverrideAuditLogVO) GetSsidNameModifiedOk() (*bool, bool)`

GetSsidNameModifiedOk returns a tuple with the SsidNameModified field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSsidNameModified

`func (o *ApOverrideAuditLogVO) SetSsidNameModified(v bool)`

SetSsidNameModified sets SsidNameModified field to given value.

### HasSsidNameModified

`func (o *ApOverrideAuditLogVO) HasSsidNameModified() bool`

HasSsidNameModified returns a boolean if a field has been set.

### GetVlanIdModified

`func (o *ApOverrideAuditLogVO) GetVlanIdModified() bool`

GetVlanIdModified returns the VlanIdModified field if non-nil, zero value otherwise.

### GetVlanIdModifiedOk

`func (o *ApOverrideAuditLogVO) GetVlanIdModifiedOk() (*bool, bool)`

GetVlanIdModifiedOk returns a tuple with the VlanIdModified field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVlanIdModified

`func (o *ApOverrideAuditLogVO) SetVlanIdModified(v bool)`

SetVlanIdModified sets VlanIdModified field to given value.

### HasVlanIdModified

`func (o *ApOverrideAuditLogVO) HasVlanIdModified() bool`

HasVlanIdModified returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


