# Dot1xSwitchSettingOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AccountVrf** | Pointer to **string** | Account VRF | [optional] 
**AccountVrfId** | Pointer to **string** | Account VRF ID | [optional] 
**AcctSourceVlanId** | Pointer to **int32** | Accounting source VLAN ID | [optional] 
**AuthSourceVlanId** | Pointer to **int32** | Auth source VLAN ID | [optional] 
**AuthVrf** | Pointer to **string** | Auth VRF | [optional] 
**AuthVrfId** | Pointer to **string** | Auth VRF ID | [optional] 
**Dot1xPorts** | Pointer to **[]int32** | Switch 802.1x enabled ports, which is valid when type is &#39;switch&#39;. | [optional] 
**Dot1xStandardPorts** | Pointer to **[]string** | Stack 802.1x enabled standard ports, which is valid when type is &#39;stack&#39;. | [optional] 
**HybridAuthPorts** | Pointer to **[]int32** | Ports using both 802.1X and MAB authentication (perform 802.1X first, and perform MAB after 802.1X fails), which is valid when type is &#39;switch&#39;. | [optional] 
**HybridAuthStandardPorts** | Pointer to **[]string** | Stack ports using both 802.1X and MAB authentication (perform 802.1X first, and perform MAB after 802.1X fails), which is valid when type is &#39;stack&#39;. | [optional] 
**MabPorts** | Pointer to **[]int32** | Deprecated, use &#39;hybridAuthPorts&#39; instead. Despite the name, this field actually represents both-authentication (802.1X + MAB fallback) ports, valid when type is &#39;switch&#39;. | [optional] 
**MabStandardPorts** | Pointer to **[]string** | Deprecated, use &#39;hybridAuthStandardPorts&#39; instead. Despite the name, this field actually represents both-authentication (802.1X + MAB fallback) stack ports, valid when type is &#39;stack&#39;. | [optional] 
**Mac** | **string** | MAC address of the switch. | 
**Selected** | Pointer to **bool** | Indicates whether the switch is selected | [optional] 
**SingleMabAuthPorts** | Pointer to **[]int32** | Ports for single MAB authentication, which is valid when type is &#39;switch&#39;. | [optional] 
**SingleMabAuthStandardPorts** | Pointer to **[]string** | Stack ports for single MAB authentication, which is valid when type is &#39;stack&#39;. | [optional] 
**StackId** | Pointer to **string** | ID of the stack. | [optional] 
**Type** | **string** | Type of the switch, either &#39;stack&#39; or &#39;switch&#39;. | 

## Methods

### NewDot1xSwitchSettingOpenApiVO

`func NewDot1xSwitchSettingOpenApiVO(mac string, type_ string, ) *Dot1xSwitchSettingOpenApiVO`

NewDot1xSwitchSettingOpenApiVO instantiates a new Dot1xSwitchSettingOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDot1xSwitchSettingOpenApiVOWithDefaults

`func NewDot1xSwitchSettingOpenApiVOWithDefaults() *Dot1xSwitchSettingOpenApiVO`

NewDot1xSwitchSettingOpenApiVOWithDefaults instantiates a new Dot1xSwitchSettingOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAccountVrf

`func (o *Dot1xSwitchSettingOpenApiVO) GetAccountVrf() string`

GetAccountVrf returns the AccountVrf field if non-nil, zero value otherwise.

### GetAccountVrfOk

`func (o *Dot1xSwitchSettingOpenApiVO) GetAccountVrfOk() (*string, bool)`

GetAccountVrfOk returns a tuple with the AccountVrf field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountVrf

`func (o *Dot1xSwitchSettingOpenApiVO) SetAccountVrf(v string)`

SetAccountVrf sets AccountVrf field to given value.

### HasAccountVrf

`func (o *Dot1xSwitchSettingOpenApiVO) HasAccountVrf() bool`

HasAccountVrf returns a boolean if a field has been set.

### GetAccountVrfId

`func (o *Dot1xSwitchSettingOpenApiVO) GetAccountVrfId() string`

GetAccountVrfId returns the AccountVrfId field if non-nil, zero value otherwise.

### GetAccountVrfIdOk

`func (o *Dot1xSwitchSettingOpenApiVO) GetAccountVrfIdOk() (*string, bool)`

GetAccountVrfIdOk returns a tuple with the AccountVrfId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountVrfId

`func (o *Dot1xSwitchSettingOpenApiVO) SetAccountVrfId(v string)`

SetAccountVrfId sets AccountVrfId field to given value.

### HasAccountVrfId

`func (o *Dot1xSwitchSettingOpenApiVO) HasAccountVrfId() bool`

HasAccountVrfId returns a boolean if a field has been set.

### GetAcctSourceVlanId

`func (o *Dot1xSwitchSettingOpenApiVO) GetAcctSourceVlanId() int32`

GetAcctSourceVlanId returns the AcctSourceVlanId field if non-nil, zero value otherwise.

### GetAcctSourceVlanIdOk

`func (o *Dot1xSwitchSettingOpenApiVO) GetAcctSourceVlanIdOk() (*int32, bool)`

GetAcctSourceVlanIdOk returns a tuple with the AcctSourceVlanId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAcctSourceVlanId

`func (o *Dot1xSwitchSettingOpenApiVO) SetAcctSourceVlanId(v int32)`

SetAcctSourceVlanId sets AcctSourceVlanId field to given value.

### HasAcctSourceVlanId

`func (o *Dot1xSwitchSettingOpenApiVO) HasAcctSourceVlanId() bool`

HasAcctSourceVlanId returns a boolean if a field has been set.

### GetAuthSourceVlanId

`func (o *Dot1xSwitchSettingOpenApiVO) GetAuthSourceVlanId() int32`

GetAuthSourceVlanId returns the AuthSourceVlanId field if non-nil, zero value otherwise.

### GetAuthSourceVlanIdOk

`func (o *Dot1xSwitchSettingOpenApiVO) GetAuthSourceVlanIdOk() (*int32, bool)`

GetAuthSourceVlanIdOk returns a tuple with the AuthSourceVlanId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthSourceVlanId

`func (o *Dot1xSwitchSettingOpenApiVO) SetAuthSourceVlanId(v int32)`

SetAuthSourceVlanId sets AuthSourceVlanId field to given value.

### HasAuthSourceVlanId

`func (o *Dot1xSwitchSettingOpenApiVO) HasAuthSourceVlanId() bool`

HasAuthSourceVlanId returns a boolean if a field has been set.

### GetAuthVrf

`func (o *Dot1xSwitchSettingOpenApiVO) GetAuthVrf() string`

GetAuthVrf returns the AuthVrf field if non-nil, zero value otherwise.

### GetAuthVrfOk

`func (o *Dot1xSwitchSettingOpenApiVO) GetAuthVrfOk() (*string, bool)`

GetAuthVrfOk returns a tuple with the AuthVrf field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthVrf

`func (o *Dot1xSwitchSettingOpenApiVO) SetAuthVrf(v string)`

SetAuthVrf sets AuthVrf field to given value.

### HasAuthVrf

`func (o *Dot1xSwitchSettingOpenApiVO) HasAuthVrf() bool`

HasAuthVrf returns a boolean if a field has been set.

### GetAuthVrfId

`func (o *Dot1xSwitchSettingOpenApiVO) GetAuthVrfId() string`

GetAuthVrfId returns the AuthVrfId field if non-nil, zero value otherwise.

### GetAuthVrfIdOk

`func (o *Dot1xSwitchSettingOpenApiVO) GetAuthVrfIdOk() (*string, bool)`

GetAuthVrfIdOk returns a tuple with the AuthVrfId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthVrfId

`func (o *Dot1xSwitchSettingOpenApiVO) SetAuthVrfId(v string)`

SetAuthVrfId sets AuthVrfId field to given value.

### HasAuthVrfId

`func (o *Dot1xSwitchSettingOpenApiVO) HasAuthVrfId() bool`

HasAuthVrfId returns a boolean if a field has been set.

### GetDot1xPorts

`func (o *Dot1xSwitchSettingOpenApiVO) GetDot1xPorts() []int32`

GetDot1xPorts returns the Dot1xPorts field if non-nil, zero value otherwise.

### GetDot1xPortsOk

`func (o *Dot1xSwitchSettingOpenApiVO) GetDot1xPortsOk() (*[]int32, bool)`

GetDot1xPortsOk returns a tuple with the Dot1xPorts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDot1xPorts

`func (o *Dot1xSwitchSettingOpenApiVO) SetDot1xPorts(v []int32)`

SetDot1xPorts sets Dot1xPorts field to given value.

### HasDot1xPorts

`func (o *Dot1xSwitchSettingOpenApiVO) HasDot1xPorts() bool`

HasDot1xPorts returns a boolean if a field has been set.

### GetDot1xStandardPorts

`func (o *Dot1xSwitchSettingOpenApiVO) GetDot1xStandardPorts() []string`

GetDot1xStandardPorts returns the Dot1xStandardPorts field if non-nil, zero value otherwise.

### GetDot1xStandardPortsOk

`func (o *Dot1xSwitchSettingOpenApiVO) GetDot1xStandardPortsOk() (*[]string, bool)`

GetDot1xStandardPortsOk returns a tuple with the Dot1xStandardPorts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDot1xStandardPorts

`func (o *Dot1xSwitchSettingOpenApiVO) SetDot1xStandardPorts(v []string)`

SetDot1xStandardPorts sets Dot1xStandardPorts field to given value.

### HasDot1xStandardPorts

`func (o *Dot1xSwitchSettingOpenApiVO) HasDot1xStandardPorts() bool`

HasDot1xStandardPorts returns a boolean if a field has been set.

### GetHybridAuthPorts

`func (o *Dot1xSwitchSettingOpenApiVO) GetHybridAuthPorts() []int32`

GetHybridAuthPorts returns the HybridAuthPorts field if non-nil, zero value otherwise.

### GetHybridAuthPortsOk

`func (o *Dot1xSwitchSettingOpenApiVO) GetHybridAuthPortsOk() (*[]int32, bool)`

GetHybridAuthPortsOk returns a tuple with the HybridAuthPorts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHybridAuthPorts

`func (o *Dot1xSwitchSettingOpenApiVO) SetHybridAuthPorts(v []int32)`

SetHybridAuthPorts sets HybridAuthPorts field to given value.

### HasHybridAuthPorts

`func (o *Dot1xSwitchSettingOpenApiVO) HasHybridAuthPorts() bool`

HasHybridAuthPorts returns a boolean if a field has been set.

### GetHybridAuthStandardPorts

`func (o *Dot1xSwitchSettingOpenApiVO) GetHybridAuthStandardPorts() []string`

GetHybridAuthStandardPorts returns the HybridAuthStandardPorts field if non-nil, zero value otherwise.

### GetHybridAuthStandardPortsOk

`func (o *Dot1xSwitchSettingOpenApiVO) GetHybridAuthStandardPortsOk() (*[]string, bool)`

GetHybridAuthStandardPortsOk returns a tuple with the HybridAuthStandardPorts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHybridAuthStandardPorts

`func (o *Dot1xSwitchSettingOpenApiVO) SetHybridAuthStandardPorts(v []string)`

SetHybridAuthStandardPorts sets HybridAuthStandardPorts field to given value.

### HasHybridAuthStandardPorts

`func (o *Dot1xSwitchSettingOpenApiVO) HasHybridAuthStandardPorts() bool`

HasHybridAuthStandardPorts returns a boolean if a field has been set.

### GetMabPorts

`func (o *Dot1xSwitchSettingOpenApiVO) GetMabPorts() []int32`

GetMabPorts returns the MabPorts field if non-nil, zero value otherwise.

### GetMabPortsOk

`func (o *Dot1xSwitchSettingOpenApiVO) GetMabPortsOk() (*[]int32, bool)`

GetMabPortsOk returns a tuple with the MabPorts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMabPorts

`func (o *Dot1xSwitchSettingOpenApiVO) SetMabPorts(v []int32)`

SetMabPorts sets MabPorts field to given value.

### HasMabPorts

`func (o *Dot1xSwitchSettingOpenApiVO) HasMabPorts() bool`

HasMabPorts returns a boolean if a field has been set.

### GetMabStandardPorts

`func (o *Dot1xSwitchSettingOpenApiVO) GetMabStandardPorts() []string`

GetMabStandardPorts returns the MabStandardPorts field if non-nil, zero value otherwise.

### GetMabStandardPortsOk

`func (o *Dot1xSwitchSettingOpenApiVO) GetMabStandardPortsOk() (*[]string, bool)`

GetMabStandardPortsOk returns a tuple with the MabStandardPorts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMabStandardPorts

`func (o *Dot1xSwitchSettingOpenApiVO) SetMabStandardPorts(v []string)`

SetMabStandardPorts sets MabStandardPorts field to given value.

### HasMabStandardPorts

`func (o *Dot1xSwitchSettingOpenApiVO) HasMabStandardPorts() bool`

HasMabStandardPorts returns a boolean if a field has been set.

### GetMac

`func (o *Dot1xSwitchSettingOpenApiVO) GetMac() string`

GetMac returns the Mac field if non-nil, zero value otherwise.

### GetMacOk

`func (o *Dot1xSwitchSettingOpenApiVO) GetMacOk() (*string, bool)`

GetMacOk returns a tuple with the Mac field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMac

`func (o *Dot1xSwitchSettingOpenApiVO) SetMac(v string)`

SetMac sets Mac field to given value.


### GetSelected

`func (o *Dot1xSwitchSettingOpenApiVO) GetSelected() bool`

GetSelected returns the Selected field if non-nil, zero value otherwise.

### GetSelectedOk

`func (o *Dot1xSwitchSettingOpenApiVO) GetSelectedOk() (*bool, bool)`

GetSelectedOk returns a tuple with the Selected field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSelected

`func (o *Dot1xSwitchSettingOpenApiVO) SetSelected(v bool)`

SetSelected sets Selected field to given value.

### HasSelected

`func (o *Dot1xSwitchSettingOpenApiVO) HasSelected() bool`

HasSelected returns a boolean if a field has been set.

### GetSingleMabAuthPorts

`func (o *Dot1xSwitchSettingOpenApiVO) GetSingleMabAuthPorts() []int32`

GetSingleMabAuthPorts returns the SingleMabAuthPorts field if non-nil, zero value otherwise.

### GetSingleMabAuthPortsOk

`func (o *Dot1xSwitchSettingOpenApiVO) GetSingleMabAuthPortsOk() (*[]int32, bool)`

GetSingleMabAuthPortsOk returns a tuple with the SingleMabAuthPorts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSingleMabAuthPorts

`func (o *Dot1xSwitchSettingOpenApiVO) SetSingleMabAuthPorts(v []int32)`

SetSingleMabAuthPorts sets SingleMabAuthPorts field to given value.

### HasSingleMabAuthPorts

`func (o *Dot1xSwitchSettingOpenApiVO) HasSingleMabAuthPorts() bool`

HasSingleMabAuthPorts returns a boolean if a field has been set.

### GetSingleMabAuthStandardPorts

`func (o *Dot1xSwitchSettingOpenApiVO) GetSingleMabAuthStandardPorts() []string`

GetSingleMabAuthStandardPorts returns the SingleMabAuthStandardPorts field if non-nil, zero value otherwise.

### GetSingleMabAuthStandardPortsOk

`func (o *Dot1xSwitchSettingOpenApiVO) GetSingleMabAuthStandardPortsOk() (*[]string, bool)`

GetSingleMabAuthStandardPortsOk returns a tuple with the SingleMabAuthStandardPorts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSingleMabAuthStandardPorts

`func (o *Dot1xSwitchSettingOpenApiVO) SetSingleMabAuthStandardPorts(v []string)`

SetSingleMabAuthStandardPorts sets SingleMabAuthStandardPorts field to given value.

### HasSingleMabAuthStandardPorts

`func (o *Dot1xSwitchSettingOpenApiVO) HasSingleMabAuthStandardPorts() bool`

HasSingleMabAuthStandardPorts returns a boolean if a field has been set.

### GetStackId

`func (o *Dot1xSwitchSettingOpenApiVO) GetStackId() string`

GetStackId returns the StackId field if non-nil, zero value otherwise.

### GetStackIdOk

`func (o *Dot1xSwitchSettingOpenApiVO) GetStackIdOk() (*string, bool)`

GetStackIdOk returns a tuple with the StackId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStackId

`func (o *Dot1xSwitchSettingOpenApiVO) SetStackId(v string)`

SetStackId sets StackId field to given value.

### HasStackId

`func (o *Dot1xSwitchSettingOpenApiVO) HasStackId() bool`

HasStackId returns a boolean if a field has been set.

### GetType

`func (o *Dot1xSwitchSettingOpenApiVO) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *Dot1xSwitchSettingOpenApiVO) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *Dot1xSwitchSettingOpenApiVO) SetType(v string)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


